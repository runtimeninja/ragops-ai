"use client";

import {
  Document,
  Page,
  Text,
  View,
  StyleSheet,
  pdf,
} from "@react-pdf/renderer";
import type { Postmortem, PostmortemContent } from "@/lib/types";

/**
 * Client-side PDF export. We render the doc with @react-pdf/renderer (already
 * in the project's deps), generate a Blob, and trigger a download — no
 * server round-trip, no headless Chromium.
 */

const styles = StyleSheet.create({
  page: { padding: 40, fontSize: 11, fontFamily: "Helvetica", lineHeight: 1.4 },
  h1: { fontSize: 20, fontWeight: 700, marginBottom: 4 },
  meta: { fontSize: 9, color: "#666", marginBottom: 16 },
  h2: { fontSize: 13, fontWeight: 700, marginTop: 14, marginBottom: 4 },
  para: { marginBottom: 8 },
  bullet: { marginLeft: 12, marginBottom: 2 },
  tlRow: { flexDirection: "row", marginBottom: 2 },
  tlTime: { width: 120, color: "#444" },
  tlEvent: { flex: 1 },
  ai: { marginBottom: 6, padding: 6, borderColor: "#ddd", borderWidth: 1, borderRadius: 3 },
  aiTitle: { fontWeight: 700, marginBottom: 2 },
  aiMeta: { fontSize: 9, color: "#666" },
});

function PostmortemDocument({
  pm,
  content,
}: {
  pm: Postmortem;
  content: PostmortemContent;
}) {
  return (
    <Document>
      <Page size="A4" style={styles.page}>
        <Text style={styles.h1}>Incident postmortem</Text>
        <Text style={styles.meta}>
          Status: {pm.status} · Last updated {new Date(pm.updated_at).toLocaleString()}
        </Text>

        {content.summary && (
          <View>
            <Text style={styles.h2}>Summary</Text>
            <Text style={styles.para}>{content.summary}</Text>
          </View>
        )}

        {content.root_cause && (
          <View>
            <Text style={styles.h2}>Root cause</Text>
            <Text style={styles.para}>{content.root_cause}</Text>
          </View>
        )}

        {content.contributing_factors && content.contributing_factors.length > 0 && (
          <View>
            <Text style={styles.h2}>Contributing factors</Text>
            {content.contributing_factors.map((f, i) => (
              <Text key={i} style={styles.bullet}>
                · {f}
              </Text>
            ))}
          </View>
        )}

        {content.impact && (
          <View>
            <Text style={styles.h2}>Impact</Text>
            <Text style={styles.bullet}>· Duration: {content.impact.duration_mins ?? 0} min</Text>
            <Text style={styles.bullet}>
              · Affected users: {content.impact.affected_users_estimate ?? 0}
            </Text>
            {content.impact.services && content.impact.services.length > 0 && (
              <Text style={styles.bullet}>
                · Services: {content.impact.services.join(", ")}
              </Text>
            )}
          </View>
        )}

        {content.timeline && content.timeline.length > 0 && (
          <View>
            <Text style={styles.h2}>Timeline</Text>
            {content.timeline.map((t, i) => (
              <View key={i} style={styles.tlRow}>
                <Text style={styles.tlTime}>{new Date(t.time).toLocaleString()}</Text>
                <Text style={styles.tlEvent}>{t.event}</Text>
              </View>
            ))}
          </View>
        )}

        {content.action_items && content.action_items.length > 0 && (
          <View>
            <Text style={styles.h2}>Action items</Text>
            {content.action_items.map((a, i) => (
              <View key={i} style={styles.ai}>
                <Text style={styles.aiTitle}>{a.task}</Text>
                <Text style={styles.aiMeta}>
                  Owner: {a.owner || "—"} · Priority: {a.priority}
                  {a.due_date ? ` · Due ${new Date(a.due_date).toLocaleDateString()}` : ""}
                </Text>
              </View>
            ))}
          </View>
        )}

        {content.lessons_learned && (
          <View>
            <Text style={styles.h2}>Lessons learned</Text>
            <Text style={styles.para}>{content.lessons_learned}</Text>
          </View>
        )}
      </Page>
    </Document>
  );
}

export async function exportPostmortemPDF(
  pm: Postmortem,
  content: PostmortemContent
): Promise<void> {
  const blob = await pdf(<PostmortemDocument pm={pm} content={content} />).toBlob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `postmortem-${pm.incident_id.slice(0, 8)}.pdf`;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}
