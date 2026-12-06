package password

import "golang.org/x/crypto/bcrypt"

// cost is how slow a hash is made, so that guessing passwords is slow too; each
// step up doubles it. A hash already stored keeps the cost it was made with.
const cost = bcrypt.DefaultCost

// maxLen is how many bytes of a password bcrypt looks at.
const maxLen = 72
