//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.media.image.filter
// jclass ImageFileFilter extends FileFilter
var ImageFileFilter__sinit int64 = 0
func ImageFileFilter__clinit() int64 {
	if (ImageFileFilter__sinit != 0) {
		return 0
	}
	ImageFileFilter__sinit = 1
	FileFilter__clinit()
	return 0
	return 0
}
func ImageFileFilter__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageFileFilter__init_0(this int64) int64 {
	FileFilter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ImageFileFilter__initFields(this)
	return 0
}
func ImageFileFilter__new_0() int64 {
	ImageFileFilter__clinit()
	var this int64 = jnew(jcid_ImageFileFilter, jsize_ImageFileFilter)
	_ = this
	ImageFileFilter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageFileFilter__m_accept_1__pO(this int64, p_f int64) int64 {
	var l_f int64 = p_f
	_ = l_f
	if jt(jm_isDirectory_0(l_f)) {
		return 1
	}
	var l_s int64 = jm_getName_0(l_f)
	_ = l_s
	if (jexc != 0) {
		return 0
	}
	var l_i int64 = String__m_lastIndexOfChar_1(l_s, 46)
	_ = l_i
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((l_i > 0))) && jt(jb((l_i < ji((jm_length_0(l_s) - 1)))))))) {
		var l_ext int64 = jm_toLowerCase_0(jm_substring_1__hI(l_s, ji((l_i + 1))))
		_ = l_ext
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jt(jm_equals_1__hS(l_ext, jr_literal(&jls_c0e7d3d3780b, "jpg"))) || jt(jm_equals_1__hS(l_ext, jr_literal(&jls_fd4af4cf6528, "jpeg")))))) {
			return 1
		}
	}
	return 0
	return 0
	return 0
}
func ImageFileFilter__m_getDescription_0(this int64) int64 {
	return jr_literal(&jls_5d24137af9bb, "Accepts .jpg and .jpeg files")
	return 0
	return 0
}
var jls_c0e7d3d3780b int64 = 0
var jls_fd4af4cf6528 int64 = 0
var jls_5d24137af9bb int64 = 0

