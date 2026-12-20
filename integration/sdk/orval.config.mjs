export default {
 api: {
  input: process.env.SPEC,
  output: {
   mode:process.env.MODE ?? 'single', client:process.env.CLIENT ?? 'fetch', target:process.env.OUTPUT,
   baseUrl:process.env.BASE_URL,
  }
 }
}
