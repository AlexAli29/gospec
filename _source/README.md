# GoSpec on GitHub Pages

This branch serves static files from the root of `gh-pages` at [alexali29.github.io/gospec](https://alexali29.github.io/gospec/). GitHub Pages requires no build step. A second checkout of the project is optional. The data snapshots and multimedia ship with the site.

## Edit and rebuild

Use Node.js 26, npm and Python 3.12 or newer. Run these commands from the branch root.

```sh
npm ci --prefix _source --ignore-scripts
npm run --prefix _source build
npm run --prefix _source check
git diff --check
```

- Edit `guide.md` in this directory. Each chapter starts with `@@Group|slug|Title|Description`. The empty slug is the quick start. Level-two headings become navigation and search entries.
- `main.mjs` produces the landing page, examples, compatibility explorer, video transcript, guide, search index, sitemap and 404 page. `core.mjs` contains shared HTML and syntax highlighting. Keep input Markdown limited to reviewed content. Site behavior and styles live in `assets/site.js` and `assets/site.css`.
- To preview locally, serve the parent directory of a checkout named `gospec`, then visit `/gospec/`. Use a static server with HTTP byte-range support to test video seeking. Smoke-test keyboard search, copy buttons, mobile menus, all nine example combinations, both matrix filters, Swagger UI, captions and chapter jumps.
- Commit rebuilt pages and sources together. Publish only from the branch root. Check the live site after the Pages workflow completes.

## Refresh the release data

Copy `reports/matrix.json` and the 22 `reports/logs/gin-*.log` files from a successful build of the tagged sources to `compatibility/`, preserving the relative paths. Verify the module versions and the toolchain before updating `compatibility/server-versions.json`. Check profile names, platform versions, hashes and counts before changing any assertions. The builder rejects incomplete reports. Compare the public release links and update the release notes, guide and example captions.

The sample source is `integration/gin/main.go`. Generate JSON and YAML in strict mode from that module. Export the create operation with `gospec explain`. For the second JSON snapshot, change just the Item ID tag to `identifier` in a temporary copy and regenerate. Verify that `gospec diff` returns 3 and refresh `diff.json`. Generate `client.ts` using the pinned Orval Fetch configuration in the guide and the illustrative loopback URL `http://127.0.0.1:8080`. The read-only [Swagger UI](../swagger/) distribution is version 5.36.0 with its notices included.

The overview is an original 95-second video with synthetic English narration, a custom score and English and Russian WebVTT tracks. Keep `timing.json`, the rendered video, chapters, transcript and caption tracks synchronized. Site fonts are self-hosted with the accompanying OFL license files.
