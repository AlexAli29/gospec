# Acceptance plan

Generated from internal/registry by go run ./cmd/matrix -plan. Targets are obligations, not support claims.

|ID|Deliverable|Gate|
|---|---|---|
|R00|Target inventory and drift check|go test ./internal/registry|
|R01|Live Gin, validators and compiled Orval|make test|
|R02|Typed loading, provenance and bounded data flow|make test-go|
|R03|HTTP transport, runtime inventory, security|make test-go|
|R04|Directional schemas, codecs and policies|make test-go|
|R05|CLI, extensions, dialects and compatibility|make test-dialects|
|R06|All servers, external corpus and codecs|make test-go|
|R07|Client and browser product|make test-e2e|
|R08|Regression, race, security and scale|make verify|
|R09|Independent review, documentation, builds and reports|make release-check|

## Independent wire expectations

- GET /api/v1/items/{id} 200 Item 404 Problem
- GET /api/v1/items?page=2 200 Page
- POST /api/v1/items Create 201 Item 400 Problem
- PATCH /api/v1/items/{id} Patch 200 Item
- DELETE /api/v1/items/{id} 204 empty
- E01 Outer name wins in either order
- E02 Equal-depth ambiguity and nil promotion
- E03 ProductGroup recursion and nil children
- E04 Separate input/output
- E05 Absent, zero, null and empty
- E06 Stable DTO move
- E07 Generic specialization
- E08 Early errors and envelopes
- E09 Authorization order
- E10 Encoded paths and repeated query
- E11 Media and multipart
- E12 Headers and streaming
- E13 JS precision and formats
- E14 Identifier collisions
- E15 Dynamic and broken packages
- E16 Cancellation, watch and cache
- E17 Compatibility changes

## 968 required base cells

Each server below × each of 22 variants, including live success and errors.

F01-fetch, F01-tags, F02-axios, F02-react-query, F03-vue-query, F03-zod, F04-openapi-fetch, F05-sdk, F05-tanstack, F05-zod, F06-client, F06-react-query, F06-zod, F07-fetch, F08-axios, F09-angular, F10-rtk, F11-fetch, F11-axios, F11-modular-fetch, F11-modular-axios, F12-fetch

Additional runs — angular, svelte-query, swr, solid-query, openapi-react-query, zodios, legacy, swagger-ui, redoc, scalar, oapi-codegen, ogen

## Target pins

|Group|ID|Source|Version|Declared license|
|---|---|---|---|---|
|tool|node-previous|node-linux-x64|24.24.0|MIT|
|tool|node-current|node|26.15.1|MIT|
|tool|hey-external|@hey-api/openapi-ts|0.87.0|MIT|
|tool|hey-fetch|@hey-api/client-fetch|0.13.1|MIT|
|tool|kubb-transport|@kubb/core|4.39.3|MIT|
|tool|redux-store|@reduxjs/toolkit|1.7.2|MIT|
|tool|angular-ts|typescript|6.0.3|Apache-2.0|
|tool|jre|Eclipse Temurin|21.0.13.1+2|GPL-2.0 with Classpath exception|
|tool|aspnetcore|Microsoft.AspNetCore.App|10.0.16|MIT|
|tool|generator|OpenAPITools/openapi-generator|7.28.0|Apache-2.0|
|tool|nswag|RicoSuter/NSwag|14.8.0|MIT|
|tool|ts-peer|typescript|5.9.3|Apache-2.0|
|tool|vue-compatible|@tanstack/vue-query|5.90.7|MIT|
|server|mux-classic|std|1.27.4|BSD-3-Clause|
|server|mux-modern|std|1.27.4|BSD-3-Clause|
|server|handler|std|1.27.4|BSD-3-Clause|
|server|handlerfunc|std|1.27.4|BSD-3-Clause|
|server|servehttp|std|1.27.4|BSD-3-Clause|
|server|nested|std|1.27.4|BSD-3-Clause|
|server|bare|std|1.27.4|BSD-3-Clause|
|server|chi|github.com/go-chi/chi/v5|v5.5.0|MIT|
|server|chi-old|github.com/go-chi/chi/v5|v5.4.0|MIT|
|server|gorilla|github.com/gorilla/mux|v1.8.1|BSD-3-Clause|
|server|httprouter|github.com/julienschmidt/httprouter|v1.3.0|BSD-3-Clause|
|server|httprate|github.com/go-chi/httprate|v0.16.1|MIT|
|server|handlers|github.com/gorilla/handlers|v1.5.2|BSD-3-Clause|
|server|fast-router|github.com/fasthttp/router|v1.5.4|BSD-3-Clause|
|server|ozzo|github.com/go-ozzo/ozzo-routing/v2|v2.6.1|MIT|
|server|goji|goji.io|v2.0.2+incompatible|MIT|
|server|gin|github.com/gin-gonic/gin|v1.12.0|MIT|
|server|gin-old|github.com/gin-gonic/gin|v1.11.0|MIT|
|server|echo4|github.com/labstack/echo/v4|v4.16.6|MIT|
|server|echo5|github.com/labstack/echo/v5|v5.5.0|MIT|
|server|fiber2|github.com/gofiber/fiber/v2|v2.52.16|MIT|
|server|fiber3|github.com/gofiber/fiber/v3|v3.8.0|MIT|
|server|beego|github.com/beego/beego/v2|v2.3.10|Apache-2.0|
|server|iris|github.com/kataras/iris/v12|v12.2.12|BSD-3-Clause|
|server|buffalo|github.com/gobuffalo/buffalo|v1.1.4|MIT|
|server|fasthttp|github.com/valyala/fasthttp|v1.83.0|MIT|
|server|restful|github.com/emicklei/go-restful/v3|v3.14.0|MIT|
|server|zero|github.com/zeromicro/go-zero|v1.11.0|MIT|
|server|kratos|github.com/go-kratos/kratos/v3|v3.0.0|MIT|
|server|kit|github.com/go-kit/kit|v0.13.0|MIT|
|server|huma-gin|github.com/danielgtaylor/huma/v2|v2.41.0|MIT|
|server|huma-chi|github.com/danielgtaylor/huma/v2|v2.41.0|MIT|
|server|goa|goa.design/goa/v3|v3.38.0|MIT|
|server|oapi-chi|github.com/oapi-codegen/oapi-codegen/v2|v2.9.0|Apache-2.0|
|server|oapi-gin|github.com/oapi-codegen/oapi-codegen/v2|v2.9.0|Apache-2.0|
|server|ogen|github.com/ogen-go/ogen|v1.27.0|Apache-2.0|
|server|swagger|github.com/go-swagger/go-swagger|v0.37.0|Apache-2.0|
|server|gateway|github.com/grpc-ecosystem/grpc-gateway/v2|v2.35.0|BSD-3-Clause|
|server|custom-http|std|1.27.4|BSD-3-Clause|
|server|custom-fast|github.com/valyala/fasthttp|v1.83.0|MIT|
|server|registry|std|1.27.4|BSD-3-Clause|
|server|dual|std|1.27.4|BSD-3-Clause|
|server|external|std|1.27.4|BSD-3-Clause|
|server|bunrouter|github.com/uptrace/bunrouter|v1.0.23|MIT|
|go|encoding/json|std|1.27.4|BSD-3-Clause|
|go|encoding/json/v2|std|1.27.4|BSD-3-Clause|
|go|github.com/json-iterator/go|github.com/json-iterator/go|v1.1.12|MIT|
|go|github.com/bytedance/sonic|github.com/bytedance/sonic|v1.16.0|Apache-2.0|
|go|github.com/mailru/easyjson|github.com/mailru/easyjson|v0.9.2|MIT|
|go|github.com/goccy/go-json|github.com/goccy/go-json|v0.12.0|MIT|
|go|encoding/xml|std|1.27.4|BSD-3-Clause|
|go|github.com/goccy/go-yaml|github.com/goccy/go-yaml|v1.19.2|MIT|
|go|github.com/vmihailenco/msgpack/v5|github.com/vmihailenco/msgpack/v5|v5.4.1|BSD-2-Clause|
|go|google.golang.org/protobuf|google.golang.org/protobuf|v1.36.12|BSD-3-Clause|
|go|google.golang.org/protobuf/encoding/protojson|google.golang.org/protobuf|v1.36.12|BSD-3-Clause|
|go|gin-bind|github.com/gin-gonic/gin|v1.12.0|MIT|
|go|echo-bind|github.com/labstack/echo/v5|v5.5.0|MIT|
|go|fiber-bind|github.com/gofiber/fiber/v3|v3.8.0|MIT|
|go|github.com/go-playground/validator/v10|github.com/go-playground/validator/v10|v10.30.6|MIT|
|go|github.com/go-ozzo/ozzo-validation/v4|github.com/go-ozzo/ozzo-validation/v4|v4.7.0|MIT|
|go|github.com/go-playground/form/v4|github.com/go-playground/form/v4|v4.5.2|MIT|
|go|github.com/gorilla/schema|github.com/gorilla/schema|v1.4.1|BSD-3-Clause|
|go|field-rule|std|1.27.4|BSD-3-Clause|
|go|struct-rule|std|1.27.4|BSD-3-Clause|
|go|gorm.io/gorm|gorm.io/gorm|v1.31.2|MIT|
|go|database/sql|std|1.27.4|BSD-3-Clause|
|go|github.com/jackc/pgx/v5|github.com/jackc/pgx/v5|v5.13.0|MIT|
|go|github.com/sqlc-dev/sqlc|github.com/sqlc-dev/sqlc|v1.31.1|MIT|
|go|github.com/google/uuid|github.com/google/uuid|v1.6.0|BSD-3-Clause|
|go|github.com/gofrs/uuid/v5|github.com/gofrs/uuid/v5|v5.5.1|MIT|
|go|github.com/shopspring/decimal|github.com/shopspring/decimal|v1.6.0|MIT|
|go|time|std|1.27.4|BSD-3-Clause|
|go|net/url|std|1.27.4|BSD-3-Clause|
|go|net/netip|std|1.27.4|BSD-3-Clause|
|go|RawMessage|std|1.27.4|BSD-3-Clause|
|go|nullable|std|1.27.4|BSD-3-Clause|
|go|money|std|1.27.4|BSD-3-Clause|
|go|middleware|std|1.27.4|BSD-3-Clause|
|go|auth|std|1.27.4|BSD-3-Clause|
|go|recovery|std|1.27.4|BSD-3-Clause|
|go|gzip|std|1.27.4|BSD-3-Clause|
|go|CORS|std|1.27.4|BSD-3-Clause|
|go|error-mapper|std|1.27.4|BSD-3-Clause|
|go|constructor|std|1.27.4|BSD-3-Clause|
|go|go.uber.org/fx|go.uber.org/fx|v1.24.0|MIT|
|go|github.com/google/wire|github.com/google/wire|v0.7.0|Apache-2.0|
|go|google.golang.org/grpc|google.golang.org/grpc|v1.86.0|Apache-2.0|
|go|github.com/ehabterra/apispec|github.com/ehabterra/apispec|v0.5.15|Apache-2.0|
|go|github.com/swaggo/swag|github.com/swaggo/swag|v1.16.6|MIT|
|go|github.com/swaggest/rest|github.com/swaggest/rest|v0.2.76|MIT|
|go|github.com/santhosh-tekuri/jsonschema/v6|github.com/santhosh-tekuri/jsonschema/v6|v6.0.3|Apache-2.0|
|go|github.com/getkin/kin-openapi|github.com/getkin/kin-openapi|v0.154.0|MIT|
|go|github.com/pb33f/libopenapi|github.com/pb33f/libopenapi|v0.45.5|MIT|
|go|github.com/oasdiff/oasdiff|github.com/oasdiff/oasdiff|v1.46.0|Apache-2.0|
|go|golang.org/x/tools|golang.org/x/tools|v0.54.0|BSD-3-Clause|
|go|golang.org/x/vuln|golang.org/x/vuln|v1.11.0|BSD-3-Clause|
|go|honnef.co/go/tools|honnef.co/go/tools|v0.8.2|MIT|
|go|go.yaml.in/yaml/v3|go.yaml.in/yaml/v3|v3.0.6|Apache-2.0, MIT|
|npm|orval|orval|8.54.0|MIT|
|npm|typescript|typescript|7.1.2|Apache-2.0|
|npm|@redocly/cli|@redocly/cli|2.97.0|MIT|
|npm|@apidevtools/swagger-parser|@apidevtools/swagger-parser|13.1.0|MIT|
|npm|openapi-typescript|openapi-typescript|7.13.0|MIT|
|npm|openapi-fetch|openapi-fetch|0.17.0|MIT|
|npm|@hey-api/openapi-ts|@hey-api/openapi-ts|0.99.0|MIT|
|npm|@kubb/core|@kubb/core|5.42.0|MIT|
|npm|@kubb/cli|@kubb/cli|5.42.0|MIT|
|npm|@openapitools/openapi-generator-cli|@openapitools/openapi-generator-cli|2.44.1|Apache-2.0|
|npm|@rtk-query/codegen-openapi|@rtk-query/codegen-openapi|2.2.0|MIT|
|npm|swagger-typescript-api|swagger-typescript-api|13.15.0|MIT|
|npm|react|react|19.3.1|MIT|
|npm|react-dom|react-dom|19.3.1|MIT|
|npm|@tanstack/react-query|@tanstack/react-query|5.108.9|MIT|
|npm|@tanstack/vue-query|@tanstack/vue-query|5.108.9|MIT|
|npm|@tanstack/solid-query|@tanstack/solid-query|5.108.9|MIT|
|npm|@tanstack/svelte-query|@tanstack/svelte-query|6.4.12|MIT|
|npm|@angular/core|@angular/core|22.3.4|MIT|
|npm|swr|swr|2.5.1|MIT|
|npm|openapi-react-query|openapi-react-query|0.5.4|MIT|
|tool|zodios-compatible|@zodios/core|10.8.1|MIT|
|npm|openapi-zod-client|openapi-zod-client|1.18.3|MIT|
|npm|svelte|svelte|5.62.0|MIT|
|npm|svelte-check|svelte-check|4.8.1|MIT|
|npm|solid-js|solid-js|1.9.21|MIT|
|npm|vite-plugin-solid|vite-plugin-solid|2.11.17|MIT|
|npm|@sveltejs/vite-plugin-svelte|@sveltejs/vite-plugin-svelte|7.3.3|MIT|
|tool|zodios-zod|zod|3.25.76|MIT|
|npm|@zodios/core|@zodios/core|10.9.6|MIT|
|npm|openapi-typescript-codegen|openapi-typescript-codegen|0.32.0|MIT|
|npm|@playwright/test|@playwright/test|1.66.1|Apache-2.0|
|npm|swagger-ui-dist|swagger-ui-dist|5.36.0|Apache-2.0|
|npm|redoc|redoc|3.4.1|MIT|
|npm|@scalar/api-reference|@scalar/api-reference|1.89.0|MIT|
|npm|zod|zod|4.6.7|MIT|
|npm|axios|axios|1.22.0|MIT|
|npm|vite|vite|8.4.4|MIT|
|npm|vue|vue|3.5.48|MIT|
|npm|@types/react|@types/react|19.3.4|MIT|
|npm|@types/react-dom|@types/react-dom|19.3.0|MIT|
|npm|@types/node|@types/node|26.6.12|MIT|
|npm|ajv|ajv|8.20.0|MIT|
|npm|ajv-formats|ajv-formats|3.0.1|MIT|
