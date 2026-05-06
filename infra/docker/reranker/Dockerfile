# IncidentIQ reranker — FastAPI + sentence-transformers cross-encoder.
#
# Image size note: the spec mentions ~150 MB but a real torch+transformers
# stack is closer to 1.2 GB even with CPU-only torch. We use the slim base
# and CPU torch wheel to keep it as small as it can reasonably be.

FROM python:3.11-slim

# Suppress huggingface telemetry and disable progress bars in container logs.
ENV PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1 \
    HF_HUB_DISABLE_TELEMETRY=1 \
    HF_HUB_DISABLE_PROGRESS_BARS=1 \
    TRANSFORMERS_NO_ADVISORY_WARNINGS=1 \
    HF_HOME=/app/.hf

WORKDIR /app

# Install system deps needed for torch (libgomp) plus curl for healthcheck.
RUN apt-get update && apt-get install -y --no-install-recommends \
        curl \
        libgomp1 \
    && rm -rf /var/lib/apt/lists/*

# Install torch CPU-only first — it's the largest dep, isolating it gives
# better layer caching on subsequent rebuilds.
RUN pip install --no-cache-dir \
        --index-url https://download.pytorch.org/whl/cpu \
        torch==2.4.1

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Pre-download model weights at build time so first request isn't blocked
# on a model download. Adds ~100 MB to image but eliminates cold-start latency.
RUN python -c "from sentence_transformers import CrossEncoder; CrossEncoder('cross-encoder/ms-marco-MiniLM-L-6-v2', device='cpu')"

COPY app.py .

EXPOSE 8081

# uvicorn directly — gunicorn would add another process layer with no benefit
# for a single-replica CPU-bound service.
CMD ["uvicorn", "app:app", "--host", "0.0.0.0", "--port", "8081"]
