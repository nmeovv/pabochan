# syntax=docker/dockerfile:1

FROM debian:trixie-slim AS build
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates clang git
ADD --checksum=sha256:48d8559540831112ae35d5699db990eec5176566eee8e3ac29505fd34e62c1e6 \
    https://github.com/anomalyco/blood/releases/download/v0.0.26/blood-0.0.26-linux-x86_64.tar.gz /tmp/blood.tar.gz
RUN mkdir /opt/blood && tar -xzf /tmp/blood.tar.gz -C /opt/blood
ENV PATH=/opt/blood:$PATH BLOOD_TOOLCHAIN=local
# The default needs AVX2, which virtual machines often hide.
ENV BLOOD_CPU=generic
WORKDIR /src
COPY package.blood package.lock ./
COPY src src
RUN --mount=type=cache,target=/root/.cache/blood blood build . -o /chan

# Debian does not package lottieconverter, so it comes from Alpine with its own libraries.
FROM alpine:3.24 AS lottie
RUN apk add --no-cache lottieconverter && mkdir /lottie \
    && cp /usr/bin/lottieconverter /lib/ld-musl-x86_64.so.1 /lottie/ \
    && ldd /usr/bin/lottieconverter | awk '$3 ~ /^\/usr\/lib/ {print $3}' | xargs -I{} cp -L {} /lottie/ \
    && printf '#!/bin/sh\nexec /opt/lottie/ld-musl-x86_64.so.1 --library-path /opt/lottie /opt/lottie/lottieconverter "$@"\n' > /lottie/run \
    && chmod +x /lottie/run

FROM debian:trixie-slim
RUN --mount=type=tmpfs,target=/var/lib/apt/lists --mount=type=tmpfs,target=/var/cache/apt \
    apt-get update && apt-get upgrade -y \
    && apt-get install -y --no-install-recommends ca-certificates curl ffmpeg libargon2-1 libcurl4t64 libssl3t64 \
    && useradd -M -u 10001 chan && install -d -o chan -g chan /data
ARG WITH_YTDLP=0
RUN --mount=type=tmpfs,target=/var/lib/apt/lists --mount=type=tmpfs,target=/var/cache/apt \
    if [ "$WITH_YTDLP" = 1 ]; then \
        echo 'deb http://deb.debian.org/debian trixie-backports main' > /etc/apt/sources.list.d/backports.list \
        && apt-get update && apt-get install -y --no-install-recommends -t trixie-backports yt-dlp; \
    fi
COPY --from=lottie /lottie /opt/lottie
RUN ln -s /opt/lottie/run /usr/local/bin/lottieconverter
COPY --from=build /chan /usr/local/bin/chan
WORKDIR /app
COPY static static
COPY migrations migrations
COPY src/captcha/sounds_ru.bin src/captcha/sounds_ru.bin
USER chan
ENV DATA_DIR=/data
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s CMD curl -fsS -o /dev/null http://127.0.0.1:8080/healthz
ENTRYPOINT ["chan"]
