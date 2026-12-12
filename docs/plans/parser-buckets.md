# Pathway-local parser buckets

Approved design: TOKEN:N records the matched value in bucket N for that parse pathway; #N matches a token by membership of its value, regardless of token kind. Buckets persist through nested rules, alternatives fork without mutation, and each Parse starts empty. A #N AST field is BucketN string; captures retain their token fields.

Implementation:
1. Parse and validate bucket syntax and cardinality; test malformed forms and normal token compatibility.
2. Carry immutable bucket history in parse matches and include its identity in rule cache keys. Emit capture/membership matches and BucketN AST fields.
3. Test accumulation, nested rules, optional/repeated matches, failed branches, cache isolation and separate calls using compiled generated parsers.
4. Remove the experimental Cursor changes, regenerate both parsers and adapt semantic custom-type access to Bucket1. Verify the shipped typedef grammar.

Validation: run grammar bucket tests, generated-parser integration tests (including race detector), and builds/tests for generated packages and semantic consumers. Report unrelated baseline failures separately.

## Result

Implemented captures and references in generated parsers. Bucket numbers are nonnegative decimal numbers (including zero); leading zeros are normalized. Quantifiers go after the bucket, e.g. `IDEN:1+`, `#1?`, `#1*`. Membership is by value alone. Bucket histories are persistent per pathway, not lexical C scopes, and reset for every Parse invocation.

Removed the experimental Cursor edits; the new implementation uses the generated runtime. Both bundled parsers were regenerated. Semantic typedef handling accepts the new declarator and Bucket1 fields.

Tests cover multiple values/buckets, nested rules, option/repetition backtracking, cache isolation, independent calls, cross-token-kind matching, malformed syntax, normalization, and the shipped typedef grammar. Bucket tests and the isolated semantic typedef test pass. The full parser suite retains the prior newline-tokenizer fixture failure; legacy semantic tests contain obsolete AST fields, and cmd/gccarl refers to the removed preprocessor.New API.
