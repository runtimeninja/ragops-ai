"""IncidentIQ reranker service.

A small FastAPI wrapper around a sentence-transformers cross-encoder. The Go
retriever calls this after pgvector hybrid search to rescore candidates with
a more accurate (but slower) model before sending to the LLM.

Latency: ~50-150ms per call for ~25 passages on CPU. Runs as a singleton
inside docker-compose; for production we'd front it with an internal ALB.
"""
from __future__ import annotations

import logging
import os
from contextlib import asynccontextmanager
from typing import List

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field
from sentence_transformers import CrossEncoder

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s %(levelname)s %(name)s - %(message)s",
)
log = logging.getLogger("reranker")

MODEL_NAME = os.getenv("RERANKER_MODEL", "cross-encoder/ms-marco-MiniLM-L-6-v2")
MAX_PASSAGES = int(os.getenv("RERANKER_MAX_PASSAGES", "100"))


class Passage(BaseModel):
    id: str
    content: str


class RerankRequest(BaseModel):
    query: str = Field(..., min_length=1)
    passages: List[Passage] = Field(default_factory=list)


class RerankResult(BaseModel):
    id: str
    score: float


class RerankResponse(BaseModel):
    results: List[RerankResult]


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Load the cross-encoder once on startup; reuse across requests."""
    log.info("loading cross-encoder model: %s", MODEL_NAME)
    app.state.model = CrossEncoder(MODEL_NAME, device="cpu")
    log.info("model ready")
    try:
        yield
    finally:
        log.info("shutting down")


app = FastAPI(
    title="IncidentIQ Reranker",
    version="0.1.0",
    lifespan=lifespan,
)


@app.get("/health")
def health() -> dict:
    """Liveness probe — does not exercise the model."""
    return {"status": "ok", "model": MODEL_NAME}


@app.post("/rerank", response_model=RerankResponse)
def rerank(req: RerankRequest) -> RerankResponse:
    """Rescore passages against the query, return them sorted desc by score.

    Empty passage list yields an empty result. Anything beyond MAX_PASSAGES is
    rejected with 400 — the caller should trim before sending.
    """
    if not req.passages:
        return RerankResponse(results=[])
    if len(req.passages) > MAX_PASSAGES:
        raise HTTPException(
            status_code=400,
            detail=f"too many passages (max {MAX_PASSAGES})",
        )

    pairs = [[req.query, p.content] for p in req.passages]
    scores = app.state.model.predict(pairs, show_progress_bar=False)

    results = [
        RerankResult(id=p.id, score=float(s))
        for p, s in zip(req.passages, scores)
    ]
    results.sort(key=lambda r: r.score, reverse=True)
    return RerankResponse(results=results)
