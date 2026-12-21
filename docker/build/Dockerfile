# The SDK's build image (an Android userland for 64-bit ARM, as the game's library needs bionic), with Go. Built by
# `make image` after the SDK's own image.
FROM hslabs/build:local
RUN yes | pkg install -y golang && go version
