// Liveness probe for Railway's healthcheck and the post-deploy check
// (specs/agent-pr-workflow.md, step 7). Unknown paths return the Nuxt HTML
// shell with a 200, so only this JSON body proves the server is up.
export default defineEventHandler(() => ({ ok: true }));
