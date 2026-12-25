FROM arm32v7/golang:1.27.5-trixie
WORKDIR /workspace

RUN apt update 
RUN apt install -y build-essential libgtk-3-dev libgtk-4-dev libwebkit2gtk-4.1-dev libgirepository1.0-dev
