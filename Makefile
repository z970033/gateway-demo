.PHONY: init pb deleteDemo

# === 設定區 ===
protoPath ?=

init:
	@if [ -z "$(name)" ]; then \
		echo "\033[1;33m❌ 請加上 name 參數，例如：make init name=grpc\033[0m"; \
		exit 1; \
	fi; \
	old_module=$$(grep '^module ' go.mod | awk '{print $$2}'); \
	if [ -z "$old_module" ]; then \
		echo "❌ 找不到 go.mod 裡的 module"; \
		exit 1; \
	fi; \
	echo "\033[1;36m🔹 將 module: $$old_module 替換成 $(name)\033[0m"; \
	find . -type f \( -name "*.go" -o -name "go.mod" -o -name "go.sum" \) | while read file; do \
		sed -i "" "s#$$old_module#$(name)#g" "$$file"; \
	done; \
	gofmt -s -w .; \
	echo "\033[1;32m✅ 替換完成\033[0m";

pb:
	@if [ -z "$(protoPath)" ]; then \
		echo "\033[1;33m❌ 請加上 protoPath 參數，例如：make $(1) protoPath=proto/demo_ctl/demo_ctl.proto\033[0m"; \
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

deleteDemo:
	@rm -rf pb/grpc_demo; \
	rm -rf proto/grpc_demo; \
	file="etc/local/ctl.yaml"; \
	sed -i "" "s#127.0.0.1:8081#{對應微服務的hosh:port}#g" "$$file"; \
	sed -i "" "s#pb/grpc_demo/demo_ctl/demo_ctl.pb#{新的pb檔}#g" "$$file"; \
	sed -i "" "s#demo_ctl.DemoService/GetDemoDetail#{pb檔的package}.{service}/{rpc}#g" "$$file"; \
	sed -i "" "s#/getdemodetail#/{服務}/{路由}#g" "$$file"; \
	sed -i "" "/- Method: get/{N;N;/Path: \/getdemoList/d;}" "$$file"; \
	sed -i "" "s#Method: get#Method: {請求方式}#g" "$$file"; \

help:
	@echo ""
	@echo "\033[1;36m📘 gateway服務 生成說明\033[0m"
	@echo ""
	@echo "\033[1;33m  make init name=<新 module 名稱>\033[0m"
	@echo "      將 go.mod 及專案內所有檔案的 module 替換成指定名稱"
	@echo ""
	@echo "\033[1;33m  make pb protoPath=<proto_path>\033[0m"
	@echo ""
	@echo "\033[1;33m  make deleteDemo\033[0m"
	@echo "      刪除 demo 相關 proto、pb、gateway 設定與路由"
	@echo ""
	@echo "\033[1;36m🔧 參數：\033[0m"
	@echo "  \033[1;33mname\033[0m          新 module 名稱，用於 init 指令替換整個專案 module"
	@echo "  \033[1;33mprotoPath\033[0m     指定要生成 descriptor 的 proto 檔案完整路徑"
	@echo "                例如 proto/demo_ctl/demo_ctl.proto"
	@echo ""
	@echo "\033[1;36m📦 生成結果：\033[0m"
	@echo "  對應的 descriptor 檔案會生成到 \033[1;33mpb/<對應子目錄>/\033[0m"
	@echo "  例如 proto/demo_ctl/demo_ctl.proto -> pb/demo_ctl/demo_ctl.pb"
	@echo ""
	@echo "\033[1;36m📌 範例：\033[0m"
	@echo "  \033[1;33mmake init name=newName\033[0m"
	@echo "  \033[1;33mmake pb protoPath=proto/demo_ctl/demo_ctl.proto\033[0m"
	@echo "  \033[1;33mmake deleteDemo\033[0m"
	@echo ""
