/// <reference path="../pb_data/types.d.ts" />

function getOrCreateLink(url: string): [core.Record | null, string | null] {
  try {
    const res = $app.findFirstRecordByFilter("links", "url = {:url}", { url });

    return [res, null];
  } catch {}

  try {
    const linkCollection = $app.findCollectionByNameOrId("links");
    const newLink = new Record(linkCollection);

    newLink.set("url", url);

    $app.save(newLink);

    return [newLink, null];
  } catch {
    return [null, "Failed to find or create link"];
  }
}

routerAdd("POST", "/api/pewterfelt/link", (e) => {
  const authRecord = e.auth;
  if (!authRecord) return e.json(401, { message: "Unauthorized" });

  const body = new DynamicModel({ url: "" });
  e.bindBody(body);
  if (!body.url) return e.json(400, { message: "URL is required" });

  const [link, error] = getOrCreateLink(body.url);
  if (error) return e.json(500, { message: error });

  try {
    const bookmarkCollection = $app.findCollectionByNameOrId("bookmarks");
    const newBookmark = new Record(bookmarkCollection);

    newBookmark.set("user", authRecord.id);
    newBookmark.set("link", link?.id);
    newBookmark.set("title", body.url);

    $app.save(newBookmark);
  } catch {
    return e.json(500, { message: "Failed to create bookmark" });
  }

  return e.json(200, {});
});
