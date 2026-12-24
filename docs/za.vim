" za syntax file
" Language:     za (za)
" Maintainer:   Daniel Horsley  <dhorsley@gmail.com>
" Last Change:  Jan 20, 2021
" Version:      9

" Version control

syntax clear
if exists("b:current_syntax")
  finish
endif

let s:shell = "za"

" set up the syntax-highlighting iskeyword
if has("patch-7.4.1141")
 exe "syn iskeyword ".&iskeyword.",-"
endif

set bg&

" Error Codes: {{{1
" ============


" Operators: {{{1
" ==========
syn match   Operator    "<<\|>>"        contained
syn match   Operator    "[!&;|^]"       contained
syn match   Operator    "\[[[^:]\|\]]"  contained


" Misc: {{{1
"======
syn match   WrapLineOperator "\\$"

syn match   Colon   '^\s*\zs:'


" String And Character Constants: {{{1
"================================
syn match Integer   "\<[-+]\=\d\+\([Ee]\=\d*\)\>"
syn match Float     "\<[-+]\=\d\+[\.]\=\d*\([Ee][-+]\=\d\+\)\=[f]\=\>"


" Comments: {{{1
"==========
syn match   Comment     "^\s*\zs#.*$"   contains=@CommentGroup
syn match   Comment     "\s\zs#.*$"     contains=@CommentGroup

" Identifiers: {{{1
"=============
syn match   idents           "\<[[:alpha:]_][[:alnum:]_\.]*\>"
syn keyword assignStatements    var global const static setglob input nextgroup=folVarLHS skipwhite

" Functions: {{{1
" ==========

syntax match time_functions "\(^|.\|\s*\)date\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)now\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)epoch_time\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)epoch_nano_time\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_diff\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)date_human\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_year\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_month\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_dom\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_dow\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_hours\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_minutes\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_seconds\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_nanos\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_zone\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)time_zone_offset\s*("he=e-1

syntax match list_functions "\(^|.\|\s*\)empty\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)col\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)fieldsort\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)head\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)tail\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)uniq\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)append\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)append_to\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)insert\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)remove\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)push_front\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)pop\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)sort\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)ssort\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)peek\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)esplit\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)sum\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)min\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)max\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)avg\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)zip\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)scan_left\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)eqlen\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)list_fill\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)list_float32\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)list_int16\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)list_int32\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)list_int8\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)list_uint16\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)list_uint32\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)list_uint64\s*("he=e-1
syntax match list_functions "\(^|.\|\s*\)list_uint8\s*("he=e-1

syntax match conversion_functions "\(^|.\|\s*\)md2ansi\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)format_currency\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)f2n\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)byte\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_int64\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_bigi\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_bigf\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_int\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_uint\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_bool\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_float\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_string\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)kind\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)type\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)typeof\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)str\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)is_number\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)char\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)asc\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)list_float\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)list_string\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)list_int\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)list_bool\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)list_bigi\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)list_bigf\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)local\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)base64e\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)base64d\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)hex_encode\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)hex_decode\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)url_encode\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)url_decode\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)json_decode\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)json_encode\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)json_format\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)json_query\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)write_struct\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)read_struct\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)btoi\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)itob\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)dtoo\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)otod\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)s2m\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)m2s\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)maxint\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)maxuint\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)maxfloat\s*("he=e-1

syntax match internal_functions "\(^|.\|\s*\)ast\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)dinfo\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)feed\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)sizeof\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)sysvar\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)varbind\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)set_depth\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)execpath\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)last\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)last_err\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)zsh_version\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)bash_version\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)bash_versinfo\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)user\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)os\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)home\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)lang\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)release_name\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)release_version\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)release_id\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)has_shell\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)has_colour\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)has_term\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)term\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)shell_pid\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)winterm\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)wininfo\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)hostname\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)argv\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)argc\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)dump\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)gdump\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)mdump\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)exec\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)eval\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)keypress\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)tokens\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)clear_line\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)key\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)clktck\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)funcref\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)thisfunc\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)thisref\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)pid\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)ppid\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)cursoron\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)cursoroff\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)cursorx\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)term_h\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)term_w\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)pane_h\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)pane_w\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)pane_r\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)pane_c\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)utf8supported\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)system\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)ansi\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)interpol\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)interpolate\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)echo\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)get_row\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)get_col\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)unmap\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)coproc\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)capture_shell\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)await\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)get_mem\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)get_cores\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)funcs\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)func_inputs\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)func_outputs\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)func_descriptions\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)func_categories\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)func_namespace_metadata\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)zainfo\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)wrap\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)permit\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)enum_names\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)enum_all\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)dup\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)expect\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)trap\s*("he=e-1

syntax match tui_functions   "\(^|.\|\s*\)tui\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)editor\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_new_style\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_new\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_template\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_clear\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_box\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_progress_reset\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_menu\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)selector\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_table\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_pager\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_progress\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_screen\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_radio\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_text\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)tui_table_select\s*("he=e-1
syntax match tui_functions   "\(^|.\|\s*\)tui_input\s*("he=e-1

syntax match rt_functions "\(^|.\|\s*\)rt::open\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::close\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::size\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::clear\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::put\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::render\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::invalidate\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::color_rgb\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::color_index\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::theme_default\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::theme_set\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::theme_get\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::create\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::set\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::get\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::add\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::remove\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::poll\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::focus\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::focused\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::post\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::submit\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::append\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::theme_from_tui\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::suspend\s*("he=e-1
syntax match rt_functions "\(^|.\|\s*\)rt::resume\s*("he=e-1

syntax match image_functions "\(^|.\|\s*\)svg_start\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_end\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_title\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_desc\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_plot\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_circle\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_ellipse\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_rect\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_square\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_roundrect\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_grid\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_line\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_polyline\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_polygon\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_text\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_image\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_def\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_def_end\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_link\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_link_end\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_group\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)svg_group_end\s*("he=e-1

syntax match package_functions "\(^|.\|\s*\)uninstall\s*("he=e-1
syntax match package_functions "\(^|.\|\s*\)is_installed\s*("he=e-1
syntax match package_functions "\(^|.\|\s*\)install\s*("he=e-1
syntax match package_functions "\(^|.\|\s*\)service\s*("he=e-1
syntax match package_functions "\(^|.\|\s*\)vcmp\s*("he=e-1

syntax match math_functions "\(^|.\|\s*\)seed\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)rand\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)randf\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)pow\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)sin\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)cos\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)tan\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)asin\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)acos\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)atan\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)sinh\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)cosh\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)tanh\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)asinh\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)acosh\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)atanh\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)ln\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)logn\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)log2\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)log10\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)round\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)rad2deg\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)deg2rad\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)pi\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)phi\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)e\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)ln2\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)ln10\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)numcomma\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)ubin8\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)uhex32\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)abs\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)floor\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)ibase\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)prec\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)atan2\s*("he=e-1
syntax match math_functions "\(^|.\|\s*\)randf32\s*("he=e-1

syntax match file_functions "\(^|.\|\s*\)file_mode\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)file_size\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)read_file\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)write_file\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)is_file\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)is_dir\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)perms\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)fopen\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)fclose\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)fseek\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)fread\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)fwrite\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)feof\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)ftell\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)fflush\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)stat\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)flock\s*("he=e-1

syntax match web_functions "\(^|.\|\s*\)download\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_download\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_custom\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_max_clients\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_get\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_head\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_post\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_display\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_serve_start\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_serve_stop\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_serve_up\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_serve_path\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_serve_log\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_serve_log_throttle\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)web_serve_decode\s*("he=e-1

syntax match db_functions "\(^|.\|\s*\)db_init\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)db_query\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)db_close\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)db_begin\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)db_commit\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)db_rollback\s*("he=e-1

syntax match string_functions "\(^|.\|\s*\)clean\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)next_match\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)stripquotes\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)stripcc\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)addansi\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)stripansi\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)pad\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)trunc\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)progress_bar\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)len\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)field\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)fields\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)get_value\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)has_start\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)has_end\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)reg_match\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)reg_filter\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)reg_replace\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)match\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)filter\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)line_match\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)line_filter\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)rvalid\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)grep\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)sgrep\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)split\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)join\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)collapse\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)substr\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)gsub\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)replace\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)trim\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)lines\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)count\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)line_head\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)line_tail\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)line_add\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)line_delete\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)line_replace\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)line_add_before\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)line_add_after\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)reverse\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)tr\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)lower\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)upper\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)format\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)ccformat\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)strpos\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)pos\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)inset\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)bg256\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)fg256\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)bgrgb\s*("he=e-1
syntax match string_functions "\(^|.\|\s*\)fgrgb\s*("he=e-1

syntax match os_functions "\(^|.\|\s*\)env\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)get_env\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)set_env\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)cd\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)cwd\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)dir\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)umask\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)chroot\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)delete\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)rename\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)copy\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)mkdir\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)mkdir_p\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)chmod\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)touch\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)chown\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)symlink\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)readlink\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)sync\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)truncate\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)temp_dir\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)temp_file\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)can_read\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)can_write\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)parent\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)is_symlink\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)is_device\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)is_pipe\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)is_socket\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)is_sticky\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)is_setuid\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)is_setgid\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)groupname\s*("he=e-1
syntax match os_functions "\(^|.\|\s*\)username\s*("he=e-1

syntax match html_functions "\(^|.\|\s*\)wpage\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wbody\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wdiv\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wa\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wimg\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)whead\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wlink\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wp\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wtable\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wthead\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wtbody\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wtr\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wth\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wtd\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wul\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wol\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wli\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wh1\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wh2\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wh3\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wh4\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)wh5\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)html_escape\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)html_unescape\s*("he=e-1

syntax match network_functions "\(^|.\|\s*\)net_interfaces\s*("he=e-1
syntax match network_functions "\(^|.\|\s*\)net_interfaces_detailed\s*("he=e-1

syntax match notify_functions "\(^|.\|\s*\)ev_watch\s*("he=e-1
syntax match notify_functions "\(^|.\|\s*\)ev_watch_close\s*("he=e-1
syntax match notify_functions "\(^|.\|\s*\)ev_watch_add\s*("he=e-1
syntax match notify_functions "\(^|.\|\s*\)ev_watch_remove\s*("he=e-1
syntax match notify_functions "\(^|.\|\s*\)ev_exists\s*("he=e-1
syntax match notify_functions "\(^|.\|\s*\)ev_event\s*("he=e-1
syntax match notify_functions "\(^|.\|\s*\)ev_mask\s*("he=e-1

syntax match sum_functions "\(^|.\|\s*\)md5sum\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha1sum\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha224sum\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha256sum\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)s3sum\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)md5sum_file\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha1sum_file\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha256sum_file\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha512sum_file\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)crc32_file\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)md5sum_bytes\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha256sum_bytes\s*("he=e-1

syntax match auto_functions "\(^|.\|\s*\)tcp_server_accept\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)tcp_server_stop\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)tcp_traceroute\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)to_typed\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)top_cpu\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)top_dio\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)top_mem\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)top_nio\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)traceroute\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)user_add\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)user_del\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)user_info\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)user_list\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)user_mod\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)values\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)yaml_delete\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)yaml_get\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)yaml_marshal\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)yaml_parse\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)yaml_set\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)zip_add\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)zip_create\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)zip_create_from_dir\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)zip_extract\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)zip_extract_file\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)zip_list\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)zip_remove\s*("he=e-1

syntax match uuid_functions "\(^|.\|\s*\)uuid_generate\s*("he=e-1
syntax match uuid_functions "\(^|.\|\s*\)uuid_parse\s*("he=e-1
syntax match uuid_functions "\(^|.\|\s*\)uuid_validate\s*("he=e-1

syntax match auto_functions "\(^|.\|\s*\)send_signal\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)pgrep\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)pkill\s*("he=e-1

syntax match unsorted_functions "\(^|.\|\s*\)levdist\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_local_variables\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ssl_cert_install_help\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)iodiff\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)disk_usage\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)netstat_established\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)squeeze\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)exreg\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)tcp_receive\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)concatenate\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ps_info\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_style\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)std\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)web_gzip_enable\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_extract_addresses\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)list_int64\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_emergency_exit\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)dot\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)det_big\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)gw_interface\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)group_info\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)intersect\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)log_exception_with_stack\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_source_location\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)group_del\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)inverse\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)resource_usage\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)gw_info\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)tcp_available\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)inverse_big\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)open_files\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)net_devices\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)web_cache_max_memory\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)det\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)format_date\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)where\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)log_exception\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)merge\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cron_parse\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)symmetric_difference\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)icmp_ping\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)is_subset\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)concat\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_default_handler\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ssl_cert_validate\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_get_body\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)tcp_close\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)quartz_to_cron\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)web_cache_enable\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)sys_load\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)matmul\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ps_tree\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)group_membership\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_global_variables\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)netstat_protocols\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)netstat_protocol\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)has_privileges\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)identity\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)web_cache_max_age\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)web_cache_cleanup_interval\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)debug_cpu_files\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)rank\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)mean\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_remove_header\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)network_stats\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_extend\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_source_context\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)gw_address\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)flatten\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)mount_info\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_message\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cmd_version\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)port_scan\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)web_cache_stats\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ps_list\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cron_validate\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)tcp_ping\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_source_line_numbers\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)web_cache_max_size\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)netstat_process\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)mem_info\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cron_next\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)anytrue\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)array_colours\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_base64_decode\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_validate\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)web_raw_send\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)logging_stats\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)group_add\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)smtp_send_with_auth\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)is_utf8\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)log_sanitise\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)http_benchmark\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)literal\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)dns_resolve\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)is_superset\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)format_time\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)argmin\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)rlen\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)difference\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)smtp_send\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)variance\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)netstat_protocol_info\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_call_chain\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)zeros\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)tcp_client\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)prod\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)is_disjoint\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)find\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)median\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)transpose\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)log_queue_status\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)netstat_interface\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)web_cache_purge\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)smtp_send_with_attachments\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)group_mod\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ps_map\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_get_attachments\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_add_header\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_parse_headers\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_base64_encode\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)email_process_template\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)netstat_listen\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)icmp_traceroute\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)tcp_send\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ones\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cpu_info\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)reshape\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)alltrue\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)format_stack_trace\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_filename\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)error_call_stack\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)exception_strictness\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)http_headers\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)netstat\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)argmax\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)group_list\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)keys\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)powershell_version\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)panic\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)stack\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)wrap_text\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)array_format\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)sys_resources\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_add_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_add_key_with_comment\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_delete_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_delete_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_get_global\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_get_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_get_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_has_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_insert_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_list_keys\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_meta_update\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_new_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_read\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_set_global\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_set_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)lock_os_thread\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)unlock_os_thread\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_set_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)ini_write\s*("he=e-1


syntax match c_functions "\(^|.\|\s*\)c_alloc\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_array\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_array_uninit\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_floats32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_floats64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_struct\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_uninit\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_float32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_float64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_float32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_float64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_float32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_float64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_float32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_float64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_as_function_ptr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_call_function_ptr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_fclose\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_fopen\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_free\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_free_struct\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_byte\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_byte_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_double\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_double_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_float\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_float_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_int16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_int16_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_int32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_int32_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_int64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_int64_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_symbol\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_uint16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_uint16_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_uint32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_uint32_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_uint64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_uint64_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_new_string\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_null\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_ptr_is_null\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_ptr_to_int\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_ptr_to_string\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_register_callback\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_register_signal_handler\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_byte\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_byte_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_double\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_double_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_float\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_float_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_int16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_int16_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_int32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_int32_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_int64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_int64_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_string\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_uint16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_uint16_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_uint32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_uint32_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_uint64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_uint64_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_unmarshal_struct\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_unregister_callback\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_bytes\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_int16s\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_int32s\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_int64s\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_int8s\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_uint16s\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_uint32s\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_uint64s\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_alloc_uint8s\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_int16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_int32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_int64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_int8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_uint16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_uint32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_uint64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_get_uint8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_int16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_int32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_int64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_int8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_uint16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_uint32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_uint64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_bulk_set_uint8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_float32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_float64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_int16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_int32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_int64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_int8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_uint16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_uint32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_uint64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_from_c_uint8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_float32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_float64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_int16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_int32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_int64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_int8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_uint16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_uint32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_uint64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_copy_to_c_uint8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_int16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_int32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_int64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_int8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_uint16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_uint32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_uint64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_get_uint8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_int16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_int32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_int64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_int8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_uint16\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_uint32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_uint64\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_array_set_uint8\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_float32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_get_float32_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_float32\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_set_float32_at_addr\s*("he=e-1
syntax match c_functions "\(^|.\|\s*\)c_unregister_signal_handler\s*("he=e-1

syntax match metrics_functions "\(^|.\|\s*\)metric_add\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)metric_deregister\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)metric_enabled\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)metric_inc\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)metric_observe\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)metric_register\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)metric_set\s*("he=e-1

syntax match internal_functions "\(^|.\|\s*\)async_wait_startup\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)resume\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)drain\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)lock\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)unlock\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)trylock\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)timeout\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)cancel\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)defined\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)import_errors\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)import_has_errors\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)autocomplete\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)autocomplete_colours\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)syntax_colours\s*("he=e-1
syntax match internal_functions "\(^|.\|\s*\)tabpager\s*("he=e-1

syntax match conversion_functions "\(^|.\|\s*\)pp\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)table\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_float32\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_int16\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_int32\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_int8\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_uint16\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_uint32\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_uint64\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)as_uint8\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)gzip_compress\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)gzip_compress_bytes\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)gzip_decompress\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)gzip_decompress_bytes\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)human_size\s*("he=e-1

syntax match string_functions "\(^|.\|\s*\)sanitisation\s*("he=e-1

syntax match os_functions "\(^|.\|\s*\)glob\s*("he=e-1

syntax match web_functions "\(^|.\|\s*\)tcp_server\s*("he=e-1

syntax match auto_functions "\(^|.\|\s*\)trace\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)dio\s*("he=e-1
syntax match auto_functions "\(^|.\|\s*\)nio\s*("he=e-1

" Za Keywords: {{{1
" ==============

syntax match tstatements "\(^\|\s\+\)\(doc\|test\|et\|endtest\|assert\)\($\|\s\+\)"
syntax match statements '\(^\|\s\+\)|\($\|\s\+\)'
syntax match statements "\( do \| to \| as \| in \| is \)"
syntax match statements "\(^\|\s\+\)\(on\|or\|if\|at\|ef\|et\|ec\|ei\|ew\|es\)\($\|\s\+\)"
syntax match statements "\(^\|\s\+\)\(end\|def\|fix\|has\|and\|not\|nop\|var\|global\|const\|static\|log\|cls\|web\)\($\|\s\+\)"
syntax match statements "\(^\|\s\+\)\(else\|step\|pane\|enum\|init\|help\|with\|case\|hist\|exit\)\($\|\s\+\)"
syntax match statements "\(^\|\s\+\)\(struct\|pause\|debug\|async\|yield\|emit\|print\|break\|endif\|while\|quiet\)\($\|\s\+\)"
syntax match statements "\(^\|\s\+\)\(resume\|module\|prompt\|return\|define\|enddef\|enable\)\($\|\s\+\)"
syntax match statements "\(^\|\s\+\)\(version\|require\|println\|showdef\|endwith\|endcase\|logging\|subject\|disable\)\($\|\s\+\)"
syntax match statements "\(^\|\s\+\)\(contains\|endwhile\|continue\)\($\|\s\+\)"
syntax match statements "\(^\|\s\+\)\(endstruct\)\($\|\s\+\)"
syntax match statements "\(^\|\s\+\)\(accessfile\|showstruct\)\($\|\s\+\)"
syntax match statements "\(^|\s\+\)\(true\|false\|nil\|NaN\|catch\|try\|endtry\|throw\|throws\|then\|lib\|macro\|namespace\|unset\|use\|uses\|bigf\|bigi\|pointer\|number\|loud\)\($\|\s\+\)"

syntax match forstatements "\(^\|\s\+\)\(foreach\|for\|ef\|endfor\)\($\|\s\+\)"

syntax match types "\sany\(\s\|$\)"
syntax match types "\sint\(\s\|$\)"
syntax match types "\suint\(\s\|$\)"
syntax match types "\sbool\(\s\|$\)"
syntax match types "\sfloat\(\s\|$\)"
syntax match types "\sstring\(\s\|$\)"
syntax match types "\smap\(\s\|$\)"
syntax match types "\sarray\(\s\|$\)"
syntax match types "\sbigf\(\s\|$\)"
syntax match types "\sbigi\(\s\|$\)"
syntax match types "\spointer\(\s\|$\)"
syntax match types "\snumber\(\s\|$\)"

" Color Matching {{{1
" ===============
syntax match colour_b0 "\[#b0\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b1 "\[#b1\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b2 "\[#b2\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b3 "\[#b3\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b4 "\[#b4\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b5 "\[#b5\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b6 "\[#b6\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b7 "\[#b7\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b0 "\[#bblack\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b1 "\[#bblue\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b2 "\[#bred\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b3 "\[#bmagenta\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b4 "\[#bgreen\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b5 "\[#bcyan\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b6 "\[#byellow\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_b7 "\[#bwhite\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote

syntax match colour_f0 "\[#0\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f1 "\[#1\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f2 "\[#2\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f3 "\[#3\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f4 "\[#4\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f5 "\[#5\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f6 "\[#6\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f7 "\[#7\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f0 "\[#fblack\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f1 "\[#fblue\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f2 "\[#fred\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f3 "\[#fmagenta\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f4 "\[#fgreen\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f5 "\[#fcyan\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f6 "\[#fyellow\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_f7 "\[#fwhite\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote

syntax match colour_normal "\[##\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote
syntax match colour_normal "\[#-\]"hs=s+1,he=e-1 containedin=DoubleQuote,BacktkQuote

" Quoting: {{{1
" ========
syn match   cSpecial    display contained "\\\(x\x\+\|\o\{1,3}\|.\|$\)" containedin=DoubleQuote,BacktkQuote
syn region  DoubleQuote   start=+L\="+ skip=+\\\\\|\\"+ end=+"+ extend
syn region  BacktkQuote   start=+L\=`+ skip=+\\\\\|\\`+ end=+`+ extend

" Extra Bracing: {{{1
" ===================

" syntax region sqBrace transparent start=/\v\[/ skip=+\\[\]]+ end=/\v\]/

" Clusters: contains=@... clusters: {{{1
"==================================
" Category-local shortened aliases
syntax match db_functions "\(^|.\|\s*\)connect\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)query\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)close\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)begin\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)commit\s*("he=e-1
syntax match db_functions "\(^|.\|\s*\)rollback\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)parse\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)from_quartz\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)next\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)validate\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)epoch\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)epoch_nano\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)human\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)hour\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)minute\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)second\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)nano\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)weekday\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)day\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)month\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)year\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)zone\s*("he=e-1
syntax match time_functions "\(^|.\|\s*\)zone_offset\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)message\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)source_location\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)source_context\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)source_line_numbers\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)call_chain\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)call_stack\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)local_variables\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)global_variables\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)default_handler\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)extend\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)emergency_exit\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)filename\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)style\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)mode\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)size\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)read\s*("he=e-1
syntax match file_functions "\(^|.\|\s*\)write\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)compress\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)decompress\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)compress_bytes\s*("he=e-1
syntax match conversion_functions "\(^|.\|\s*\)decompress_bytes\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)page\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)body\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)div\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)a\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)img\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)head\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)link\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)p\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)table\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)thead\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)tbody\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)tr\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)th\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)td\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)h1\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)h2\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)h3\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)h4\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)h5\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)ol\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)ul\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)li\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)escape\s*("he=e-1
syntax match html_functions "\(^|.\|\s*\)unescape\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)start\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)end\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)title\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)desc\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)plot\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)circle\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)ellipse\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)rect\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)roundrect\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)square\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)line\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)polyline\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)polygon\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)text\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)grid\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)def\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)def_end\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)group\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)group_end\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)link\s*("he=e-1
syntax match image_functions "\(^|.\|\s*\)link_end\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)read\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)write\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)meta_update\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)get_global\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)set_global\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)new_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)insert_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)delete_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)add_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)set_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)delete_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)get_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)has_key\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)list_keys\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)get_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)set_section\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)add_key_with_comment\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)enabled\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)register\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)deregister\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)inc\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)add\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)set\s*("he=e-1
syntax match metrics_functions "\(^|.\|\s*\)observe\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)stats\s*("he=e-1
syntax match network_functions "\(^|.\|\s*\)interfaces\s*("he=e-1
syntax match network_functions "\(^|.\|\s*\)interfaces_detailed\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)send\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)send_with_auth\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)send_with_attachments\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)md5\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha1\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha224\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)sha256\s*("he=e-1
syntax match sum_functions "\(^|.\|\s*\)s3\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)new\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)style\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)box\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)screen\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)text\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)pager\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)menu\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)progress\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)progress_reset\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)clear\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)template\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)table\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)table_select\s*("he=e-1
syntax match tui_functions "\(^|.\|\s*\)radio\s*("he=e-1
syntax match uuid_functions "\(^|.\|\s*\)generate\s*("he=e-1
syntax match uuid_functions "\(^|.\|\s*\)parse\s*("he=e-1
syntax match uuid_functions "\(^|.\|\s*\)validate\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)head\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)get\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)custom\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)post\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)raw_send\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)serve_start\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)serve_start_tls\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)serve_stop\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)serve_up\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)serve_path\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)serve_log_throttle\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)display\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)serve_decode\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)reply\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)reply_file\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)serve_log\s*("he=e-1
syntax match web_functions "\(^|.\|\s*\)max_clients\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cache_enable\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cache_max_size\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cache_max_age\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cache_cleanup_interval\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cache_max_memory\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cache_purge\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)cache_stats\s*("he=e-1
syntax match unsorted_functions "\(^|.\|\s*\)gzip_enable\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)parse\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)marshal\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)get\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)set\s*("he=e-1
syntax match yaml_functions "\(^|.\|\s*\)delete\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)create\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)create_from_dir\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)extract\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)extract_file\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)entries\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)add\s*("he=e-1
syntax match zip_functions "\(^|.\|\s*\)remove\s*("he=e-1

syn cluster Functions       contains=list_functions,time_functions,conversion_functions,internal_functions,os_functions,package_functions,math_functions,file_functions,web_functions,db_functions,string_functions,image_functions,html_functions,network_functions,notify_functions,sum_functions,yaml_functions,zip_functions,uuid_functions,c_functions,metrics_functions,auto_functions,tui_functions,rt_functions
syn cluster ArithParenList  contains=Float,Integer,Operator,SingleQuote,Variable,CtrlSeq,Paren,Functions

" Arithmetic Parenthesized Expressions: {{{1
" =====================================
syn region Paren start='[^$]\zs(\%(\ze[^(]\|$\)' end=')' contains=@ArithParenList


" Synchronization: {{{1
" ================
if !exists("sh_minlines")
  let sh_minlines = 400
endif
if !exists("sh_maxlines")
  let sh_maxlines = 2 * sh_minlines
endif
exec "syn sync minlines=" . sh_minlines . " maxlines=" . sh_maxlines


hi def link idents       Identifiers
hi def link types        Types

" Default Highlighting: {{{1
" =====================
hi def link Quote   Operator
hi def link Colon   Comment
hi def link DoubleQuote String
hi def link BacktkQuote String
hi def link Loop    fstatements
hi def link NoQuote DoubleQuote
hi def link Pattern String
hi def link Paren   Arithmetic
hi def link QuickComment    Comment
hi def link Range   Operator
hi def link SingleQuote String
hi def link SubShRegion Operator
hi def link WrapLineOperator    Operator
hi def link notify_functions functionlist
hi def link network_functions functionlist
hi def link time_functions functionlist
hi def link list_functions functionlist
hi def link conversion_functions functionlist
hi def link internal_functions functionlist
hi def link os_functions functionlist
hi def link package_functions functionlist
hi def link math_functions functionlist
hi def link file_functions functionlist
hi def link web_functions functionlist
hi def link db_functions functionlist
hi def link string_functions functionlist
hi def link html_functions functionlist
hi def link image_functions functionlist
hi def link sum_functions functionlist
hi def link yaml_functions functionlist
hi def link zip_functions functionlist
hi def link uuid_functions functionlist
hi def link c_functions functionlist
hi def link metrics_functions functionlist
hi def link auto_functions functionlist
hi def link rt_functions functionlist

if !exists("g:sh_no_error")
 hi def link CondError      Error
 hi def link CaseError      Error
 hi def link IfError        Error
 hi def link InError        Error
endif

hi def link Arithmetic          Special
hi def link Comment             comment
hi def link Conditional         Conditional
hi def link CtrlSeq             Special
hi def link ExprRegion          Delimiter
hi def link Operator            Operator
hi def link Set                 statements
hi def link assignStatements    statements
hi def link StringLiteral       String
hi def link Float               Numbers
hi def link Integer             Numbers
" hi def link sqBrace             MatchParen

hi Normal       ctermfg=blue ctermbg=NONE
hi comment      ctermfg=red
hi Constant     ctermfg=darkGreen cterm=bold
hi statements   ctermfg=darkBlue
hi fstatements  ctermfg=lightBlue
hi tstatements  ctermfg=magenta
hi Identifiers  ctermfg=darkYellow
hi ErrorMsg     ctermfg=black ctermbg=red
hi WarningMsg   ctermfg=black ctermbg=green
hi MatchParen   ctermbg=blue ctermfg=yellow
hi InnerBrace   ctermbg=darkGray ctermfg=blue
hi Error        ctermbg=red
hi functionlist ctermfg=Gray cterm=italic
hi Search       ctermbg=darkGray ctermfg=blue
hi LineNr       ctermfg=blue
hi title        ctermfg=darkGray
hi ShowMarksHL  cterm=bold ctermfg=yellow ctermbg=black
hi StatusLineNC ctermfg=lightBlue ctermbg=darkBlue
hi StatusLine   cterm=bold ctermfg=cyan ctermbg=blue
hi clear Visual
hi Visual       term=reverse cterm=reverse cterm=reverse
hi DiffChange   ctermbg=darkGreen
hi diffOnly ctermfg=red cterm=bold

hi colour_b0    ctermbg=black ctermfg=white
hi colour_b1    ctermbg=blue ctermfg=white
hi colour_b2    ctermbg=red ctermfg=white
hi colour_b3    ctermbg=magenta ctermfg=white
hi colour_b4    ctermbg=green ctermfg=white
hi colour_b5    ctermbg=cyan ctermfg=black
hi colour_b6    ctermbg=yellow ctermfg=black
hi colour_b7    ctermbg=gray ctermfg=black

hi colour_f0    ctermfg=darkGray ctermbg=black
hi colour_f1    ctermfg=blue ctermbg=black
hi colour_f2    ctermfg=red ctermbg=black
hi colour_f3    ctermfg=magenta ctermbg=black
hi colour_f4    ctermfg=green ctermbg=black
hi colour_f5    ctermfg=cyan ctermbg=black
hi colour_f6    ctermfg=yellow ctermbg=black
hi colour_f7    ctermfg=white ctermbg=black

hi colour_normal ctermfg=white ctermbg=darkGreen

hi Types        ctermfg=magenta
hi Numbers      ctermfg=lightBlue
hi String ctermfg=green

" Set Current Syntax: {{{1
" ===================
let b:current_syntax = "za"

