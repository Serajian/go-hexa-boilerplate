package httpserver

// templatesGlob matches the HTML templates the router loads, relative to the
// working directory the app runs from (the repository root, or /app in the image).
const templatesGlob = "public/templates/*.html"

// docsUser is the basic-auth user of the Swagger UI; its password comes from config.
const docsUser = "admin"
