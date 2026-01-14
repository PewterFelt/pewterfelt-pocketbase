/// <reference path="../pb_data/types.d.ts" />

onRecordAfterCreateSuccess((e) => {
  // e.app
  // e.record

  // TODO: tag bookmark here

  e.next();
}, "bookmarks");
