
all_errors: check-jq
	@files=$$(echo $(FILES) | tr ',' '\n' | grep -v 'AllError.json'); \
	jq -s 'reduce .[] as $$f ([]; . + ($$f // [])) | map(select(.type=="error")) | unique_by(tostring) | sort_by(.name // "")' $$files

create-mapping:
	@mkdir -p mapping
	@make process-abi TYPE=error OUTPUT=mapping/error.txt
	@time make process-abi TYPE=event OUTPUT=mapping/event.txt
	@time make process-abi TYPE=function OUTPUT=mapping/function.txt

create-mapping2:
	@mkdir -p mapping
	@make process-abi2 TYPE=error OUTPUT=mapping/error.txt
	@time make process-abi2 TYPE=event OUTPUT=mapping/event.txt
	@time make process-abi2 TYPE=function OUTPUT=mapping/function.txt

# make print-network NETWORK=sepolia
# make print-network
print-network:
	@echo "Network is: $(NETWORK)"

genGoClean:
	@if [ -d "contracts.go" ]; then \
        rm -r ./contracts.go; \
    fi;

# make genGo FILE=./abi/HKGXToken.json
# make genGo FILE=./abi/HKGXToken.json TypeName=MyCustomToken
# make genGo FILE=./abi/HKGXToken.json ONLYPACK=1
# make genGo FILE=./abi/HKGXToken.json ONLYPACK=1 TypeName=MyCustomTokenPack
# make genGo FILE=./abi/HKGXToken.json PKG=mypkg
# make genGo FILE=./abi/HKGXToken.json PKG=mypkg PACKPKG=mypackpkg
# make genGo FILE=./abi/HKGXToken.json ONLYPACK=1 REQUIRED_BIN=1

genGo: check-abigen
	$(eval INPUT := $(FILE))
	$(eval FILENAME := $(notdir $(basename $(INPUT))))

	$(eval TYPE_NAME_TO_USE := $(if $(TypeName),$(TypeName),$(FILENAME)))
	$(eval PKG_NAME := $(if $(PKG),$(PKG),contract))
	$(eval PACK_PKG_NAME := $(if $(PACKPKG),$(PACKPKG),$(if $(ONLYPACK),$(if $(PKG),$(PKG),contractpack),contractpack)))

	@# create dir
	@mkdir -p ./contracts.go
	@mkdir -p ./scripts
	@curl -s -o ./scripts/enhance.py https://raw.githubusercontent.com/donutnomad/eths/main/scripts/enhance.py

ifneq ($(ONLYPACK),)
	@# ONLYPACK mode
ifneq ($(REQUIRED_BIN),)
	@# ONLYPACK with BIN required
	$(eval BYTECODE := $(call get_bytecode))
	@if [ -z "$(BYTECODE)" ]; then \
		echo "$(FILENAME) bytecode not found. Please ensure 'get_bytecode' function is properly defined and returns bytecode for $(FILENAME)"; \
		exit 1; \
	fi
	@echo "$(BYTECODE)" > .tmp.bin
	@abigen -v2 -pkg $(PACK_PKG_NAME) --abi "$(INPUT)" --type "$(TYPE_NAME_TO_USE)" --bin .tmp.bin --alias eip712Domain="$(TYPE_NAME_TO_USE)Eip712Domain" --out "./contracts.go/$(TYPE_NAME_TO_USE)Pack.go"
	python3 ./scripts/enhance.py "./contracts.go/$(TYPE_NAME_TO_USE)Pack.go"
	@rm -rf .tmp.bin
else
	@# ONLYPACK without BIN
	@abigen -v2 -pkg $(PACK_PKG_NAME) --abi "$(INPUT)" --type "$(TYPE_NAME_TO_USE)" --alias eip712Domain="$(TYPE_NAME_TO_USE)Eip712Domain" --out "./contracts.go/$(TYPE_NAME_TO_USE)Pack.go"
	python3 ./scripts/enhance.py "./contracts.go/$(TYPE_NAME_TO_USE)Pack.go"
endif
else
	@# Generate both contract and contractpack files
	$(eval BYTECODE := $(call get_bytecode))
	@if [ -z "$(BYTECODE)" ]; then \
		echo "$(FILENAME) bytecode not found. Please ensure 'get_bytecode' function is properly defined and returns bytecode for $(FILENAME)"; \
		exit 1; \
	fi
	@echo "$(BYTECODE)" > .tmp.bin
	@abigen -pkg $(PKG_NAME) --abi "$(INPUT)" --type "$(TYPE_NAME_TO_USE)" --bin .tmp.bin --alias eip712Domain="$(TYPE_NAME_TO_USE)Eip712Domain" --out "./contracts.go/$(TYPE_NAME_TO_USE).go"
	@abigen -v2 -pkg $(PACK_PKG_NAME) --abi "$(INPUT)" --type "$(TYPE_NAME_TO_USE)" --alias eip712Domain="$(TYPE_NAME_TO_USE)Eip712Domain" --out "./contracts.go/$(TYPE_NAME_TO_USE)Pack.go"
	python3 ./scripts/enhance.py "./contracts.go/$(TYPE_NAME_TO_USE)Pack.go"
	@rm -rf .tmp.bin
endif
	@rm ./scripts/enhance.py



define EXTRACT_FUNCTIONS
jq -r --arg type "$(1)" '                                  \
  def type_to_str:                                         \
    if .type == "tuple" then                              \
      "(" + (.components | map(type_to_str) | join(",")) + ")" \
    else                                                   \
      .type                                                \
    end;                                                   \
                                                           \
  .[] |                                                    \
  select(.type == $$type) |                                \
  .name + "(" + (.inputs | map(type_to_str) | join(",")) + ")"'
endef
process-abi: $(wildcard abi/*.json)
	@make check-jq
	@> .tmp_sigs.txt
	@for file in $^; do \
		$(call EXTRACT_FUNCTIONS,$$TYPE) "$$file" | \
		while read -r func_sig; do \
			if [ "$$TYPE" = "event" ]; then \
				echo "$$(cast sig-event "$$func_sig") $$func_sig $$(basename "$$file")"; \
			else \
				echo "$$(cast sig "$$func_sig") $$func_sig $$(basename "$$file")"; \
			fi; \
		done >> .tmp_sigs.txt; \
	done

	@python3 -c "import sys; data = {}; \
	[ \
		(data.setdefault(func, {'sig': sig, 'files': set()})['files'].add(file)) \
		for line in open('.tmp_sigs.txt') \
		for sig, func, file in [line.strip().split(' ', 2)] \
	]; \
	[ \
		print(f\"{data[func]['sig']}: {func}: {', '.join(sorted(data[func]['files']))}\") \
		for func in sorted(data.keys(), key=lambda x: x.split('(')[0]) \
	]" > $(OUTPUT)

	@rm -f .tmp_sigs.txt

process-abi2: $(wildcard abi/*.json)
	@make check-jq
	@> .tmp_sigs.txt
	@for file in $^; do \
		$(call EXTRACT_FUNCTIONS,$$TYPE) "$$file" | \
		while read -r func_sig; do \
			if [ "$$TYPE" = "event" ]; then \
				echo "$$(cast sig-event "$$func_sig") $$func_sig $$(basename "$$file")"; \
			else \
				echo "$$(cast sig "$$func_sig") $$func_sig $$(basename "$$file")"; \
			fi; \
		done >> .tmp_sigs.txt; \
	done

	@python3 -c "import sys; data = {}; \
	[ \
		(data.setdefault(func, {'sig': sig, 'files': set()})['files'].add(file)) \
		for line in open('.tmp_sigs.txt') \
		for sig, func, file in [line.strip().split(' ', 2)] \
	]; \
	[ \
		print(f\"{data[func]['sig']}: {func}\") \
		for func in sorted(data.keys(), key=lambda x: x.split('(')[0]) \
	]" > $(OUTPUT)

	@rm -f .tmp_sigs.txt

extract-bin: check-jq
	@mkdir -p bin
	@find artifacts/contracts/ -type f -name "*.json" -exec sh -c '\
		filename=$$(basename "$$1" .json); \
		bytecode=$$(jq -r ".bytecode" "$$1"); \
		[ -n "$$bytecode" ] && [ "$$bytecode" != "null" ] && echo "$$bytecode" > "bin/$$filename.bin" \
	' sh {} \;

define get_bytecode
$(shell find artifacts/contracts/ -type f -name "$(FILENAME).json" -exec sh -c 'jq -r ".bytecode" "$$1"' sh {} \;)
endef

check-abigen:
	@command -v abigen >/dev/null 2>&1 || (echo "Installing abigen..." && go install github.com/ethereum/go-ethereum/cmd/abigen@latest)

check-jq:
	@command -v jq >/dev/null 2>&1 || ( \
		echo "jq not found, installing via brew..."; \
		brew install jq || (echo "Failed to install jq via brew. Please install it manually." && exit 1); \
		echo "jq installed successfully."; \
	)