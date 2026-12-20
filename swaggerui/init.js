const config = {
  dom_id: '#swagger-ui',
  url: '../openapi.json',
  deepLinking: true,
  validatorUrl: null,
  queryConfigEnabled: false,
}
if (document.getElementById('swagger-ui').hasAttribute('data-read-only')) {
  config.supportedSubmitMethods = []
}
SwaggerUIBundle(config)
