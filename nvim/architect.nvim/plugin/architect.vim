" Architect.nvim plugin
" Provides system architecture visualization

if exists('g:loaded_architect')
  finish
endif
let g:loaded_architect = 1

" Commands
command! Architect lua require("architect").open()
command! ArchitectToggle lua require("architect").toggle()
command! ArchitectClose lua require("architect").close()
command! ArchitectCheck lua require("architect").check_daemon()
