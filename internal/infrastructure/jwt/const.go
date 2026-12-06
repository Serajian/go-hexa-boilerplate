package jwt

import gojwt "github.com/golang-jwt/jwt/v5"

// signingMethod is the only algorithm signed and accepted.
var signingMethod = gojwt.SigningMethodHS256

// minSecretLen is the shortest accepted HS256 secret: 256 bits.
const minSecretLen = 32
