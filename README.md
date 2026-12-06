# Giky public catalog gateway for Traefik

A local Traefik middleware for teams that need one shared, read-only route for the [Giky API](https://gikyapi.com/) model catalog while leaving account and generation traffic out of that route. It forwards GET and HEAD for /api/catalog, clears query strings, request bodies, URL user information and common client credential headers, and rejects the other routes before they reach the next HTTP handler.

Configure the middleware on a dedicated catalog router. Its behavior does not replace TLS, ingress access policies, or authorization for separate endpoints. For the published API contract see the [Giky API developer docs](https://gikyapi.com/docs/). This plugin does not fetch media, read account content, or invoke generation.

The module is github.com/shisan12323/giky-public-catalog-traefik. Set catalogPath to /api/catalog. The [Traefik plugin guide](https://plugins.traefik.io/install) shows how to add a local plugin and attach it to a router. Tests use only a local synthetic backend. Production deployment is a separate operation.
