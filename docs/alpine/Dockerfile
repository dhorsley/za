# Runtime image for the Alpine/musl FFI Za build and PCRE2-via-FFI example.
#
# Build context: this directory (docs/alpine) containing:
#   za            - pre-built Alpine FFI binary (for example from `./build alpineffi strip`)
#   pcre2.mod     - PCRE2 FFI module
#   test_pcre2.za - example/test script (entry point)
#
# Build and run:
#   cp /path/to/za.alpine.ffi ./za
#   docker build -t za-alpine-ffi .
#   docker run --rm za-alpine-ffi

FROM alpine:3.20

# libffi is loaded by za at runtime (dlopen) for FFI.
# pcre2 provides libpcre2-8.so.0, loaded by pcre2.mod.
RUN apk add --no-cache libffi pcre2

WORKDIR /opt/zascanner

COPY za /usr/local/bin/za
RUN chmod 0755 /usr/local/bin/za

COPY pcre2.mod test_pcre2.za /opt/zascanner/

ENTRYPOINT ["/usr/local/bin/za", "-a", "/opt/zascanner/test_pcre2.za"]
