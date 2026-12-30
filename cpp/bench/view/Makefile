# Runs in pabochan-build: make -j2 -f /project/bench/view/Makefile
P := /project
O := /tmp/view-build
SRC := $(P)/bench/view/compare_view.cpp $(wildcard $(P)/src/view/*.cpp $(P)/src/markup/*.cpp $(P)/src/i18n/*.cpp)
OBJ := $(notdir $(SRC:.cpp=.o))
FLAGS := -std=c++20 -Wall -Wextra -Wpedantic -I$(P)/src -MMD -MP
SAN := -fsanitize=address,undefined -fno-sanitize-recover=all
VPATH := $(sort $(dir $(SRC)))

all: $(O)/plain/compare $(O)/san/compare
$(O)/plain/compare: $(addprefix $(O)/plain/,$(OBJ))
	g++ $^ -o $@
$(O)/san/compare: $(addprefix $(O)/san/,$(OBJ))
	g++ $(SAN) $^ -o $@
$(O)/plain/%.o: %.cpp | $(O)/plain
	g++ $(FLAGS) -O2 -c $< -o $@
$(O)/san/%.o: %.cpp | $(O)/san
	g++ $(FLAGS) -O1 -g $(SAN) -c $< -o $@
$(O)/plain $(O)/san:
	mkdir -p $@
-include $(wildcard $(O)/*/*.d)
