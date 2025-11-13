.PHONY: pb

# === 設定區 ===
protoPath ?=

pb:
	@if [ -z "$(protoPath)" ]; then \
		echo "\033[1;33m❌ 請加上 protoPath 參數，例如：make $(1) protoPath=proto/demo/demo_ctlag.proto\033[0m"; \
		exit 1; \
	fi; \
	if [ ! -f "$(protoPath)" ]; then \
		echo "\033[1;33m❌ $(protoPath) 不存在，請檢查檔案\033[0m"; \
		exit 1; \
	fi; \
	proto_file=$$(basename "$(protoPath)" .proto); \
	pb_dir=$$(dirname "$(protoPath)" | sed 's#^proto#pb#'); \
	if [ ! -d "$$pb_dir" ]; then \
		mkdir -p "$$pb_dir"; \
	fi; \
	desc_file="$$pb_dir/$$proto_file.pb"; \
	protoc --descriptor_set_out=$$desc_file $(protoPath); \
	echo "\033[1;32m✅ $$desc_file 生成完成\033[0m";

help:
	@echo ""
	@echo "\033[1;36m📘 gateway服務 生成說明\033[0m"
	@echo ""
	@echo "\033[1;33m  make pb protoPath=<proto_path>\033[0m"
	@echo ""
	@echo "\033[1;36m🔧 參數：\033[0m"
	@echo "  \033[1;33mprotoPath\033[0m     指定要生成 descriptor 的 proto 檔案完整路徑"
	@echo "                        例如 proto/demo/demo_ctlag.proto"
	@echo ""
	@echo "\033[1;36m📦 生成結果：\033[0m"
	@echo "  對應的 descriptor 檔案會生成到 \033[1;33mpb/<對應子目錄>/\033[0m"
	@echo "  例如 proto/demo/demo_ctlag.proto -> pb/demo/demo_ctlag.pb"
	@echo ""
	@echo "\033[1;36m📌 範例：\033[0m"
	@echo "  \033[1;33mmake pb protoPath=proto/demo/demo_ctlag.proto\033[0m"
	@echo ""
