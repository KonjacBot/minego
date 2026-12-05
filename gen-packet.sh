#!/bin/sh
# Regenerate every packet codec (pkg/protocol/**/codecs.go) from the codec:gen structs.
exec go run ./tools/codecgen "$@"
