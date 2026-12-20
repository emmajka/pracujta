package publicid

import "crypto/rand"

// alphabet is lowercase Crockford base32: no i, l, o or u.
const alphabet = "0123456789abcdefghjkmnpqrstvwxyz"

const length = 10

// Generator creates public IDs: the identifiers shown in URLs and API
// responses. The internal UUID never leaves the backend.
//
// Why a separate ID: a UUIDv7 starts with its creation time (RFC 9562), and
// the public ID can change without touching primary or foreign keys.
//
// Format: 10 random characters (50 bits) of lowercase Crockford base32, which
// is the digits and letters without i, l, o and u. There are no look-alike
// characters (0/o, 1/l/i), only one case, and u is gone so accidental
// obscene words are less likely. It has no "-", which will separate a URL
// slug from the ID.
//
// Randomness: crypto/rand, so an ID reveals nothing about any other. An ID is
// not a secret. Access control must never rely on it being hard to guess.
//
// Collisions: among n IDs of one table the expected number of colliding pairs
// is n*n / 2^51. That is 0.002 at 2M IDs, 0.04 at 10M and 0.7 at 40M. The
// UNIQUE constraints job_postings_public_id_key and employers_public_id_key
// catch a duplicate. The repo then reports it, and the use case retries with
// new IDs, up to 5 attempts, before it fails the request. The two retry loops
// are CreateJobPosting in jobs and RegisterEmployer in employers.
//
// Changes: the database does not check the format, so the application can
// change it later. Every ID already issued must keep working.
//
// Rejected: sequences (enumerable, reveal volume), time-based IDs (reveal
// creation time) and IDs derived from content (change when it changes).
type Generator struct{}

func NewGenerator() *Generator {
	return &Generator{}
}

func (*Generator) NewPublicID() string {
	buf := make([]byte, length)
	// Read never returns an error: it crashes the program if the OS fails.
	_, _ = rand.Read(buf)

	for i := range buf {
		// 256 is a multiple of 32, so masking adds no bias.
		buf[i] = alphabet[buf[i]&31]
	}

	return string(buf)
}
