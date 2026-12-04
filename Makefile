NAME := demae-con
SRC := main.go
COMMAND := /bin/sh

all: build

build:
	go build -o $(NAME) $(SRC)

run: build
	sudo ./$(NAME) run $(COMMAND)

fclean:
	rm -f $(NAME)

re: fclean all

.PHONY: all build run fclean re