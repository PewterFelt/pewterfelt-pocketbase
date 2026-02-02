/// <reference path="../pb_data/types.d.ts" />

onRecordAfterCreateSuccess((e) => {
  $app.expandRecord(e.record, ["link"], null);

  try {
    const res = $http.send({
      url: `${$os.getenv("PEWTERFELT_AI_URL")}/api/tag`,
      method: "POST",
      body: JSON.stringify({
        url: e.record?.expandedOne("link").get("url"),
        tags: [],
      }),
      headers: {
        "content-type": "application/json",
        Authorization: `Bearer ${$os.getenv("PEWTERFELT_AI_KEY")}`,
      },
      timeout: 120,
    });

    /**
     * @type {{ tags: string[], metadata: Record<string, string | null> | null, content: string }}
     */
    const data = res.json;

    if (data.detail) {
      throw new Error(data.detail);
    }

    const {
      tags: generatedTags,
      // metadata: { favicon, meta_image, title },
      // content,
    } = data;

    $app.logger().debug("Generated Tags:", typeof generatedTags);
  } catch (error) {
    $app.logger().error("Tag generation failed:", error.message);
  }

  e.next();
}, "bookmarks");
