// Bind the independently generated schemas to the common runtime assertions.
export {
 zCreate as PostApiV1ItemsBody,
 zItem as PostApiV1ItemsResponse,
 zGetApiV1ItemsIdResponse as GetApiV1ItemsIdResponse,
 zPage as GetApiV1ItemsResponse,
 zPatch as PatchApiV1ItemsIdBody,
 zPatchApiV1ItemsIdResponse as PatchApiV1ItemsIdResponse,
 zDeleteApiV1ItemsIdResponse as DeleteApiV1ItemsIdResponse
} from './hey/zod.gen.js'
