FROM golang:1.25 AS development

WORKDIR /app

COPY . /app/

RUN go install github.com/air-verse/air@latest

CMD [ "air", "." ]
