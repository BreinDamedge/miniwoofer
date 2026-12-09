-- sets up lsp configuration for wasm build target
return {
	"neovim/nvim-lspconfig",
	opts = {
		servers = {
			gopls = {
				settings = {
					gopls = {
						env = {
							GOOS = "js",
							GOARCH = "wasm",
						},
					},
				},
			},
		},
	},
}
