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
// jpackage org.allbinary.logic.io.file.directory
// jclass SubDirectory extends Object
// jfield SubDirectory directory
var SubDirectory__sinit int64 = 0
var SubDirectory__sv_instance int64 = 0
func SubDirectory__sget_instance() int64 {
	SubDirectory__clinit()
	return SubDirectory__sv_instance
	return 0
}
func SubDirectory__sset_instance(v int64) int64 {
	SubDirectory__clinit()
	SubDirectory__sv_instance = v
	return v
	return 0
}
func SubDirectory__clinit() int64 {
	if (SubDirectory__sinit != 0) {
		return 0
	}
	SubDirectory__sinit = 1
	Object__clinit()
	SubDirectory__sv_instance = SubDirectory__new_0()
	return 0
	return 0
}
func SubDirectory__initFields(this int64) int64 {
	SubDirectory__uset_directory(this, Directory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SubDirectory__s_getInstance_0() int64 {
	SubDirectory__clinit()
	return SubDirectory__sget_instance()
	return 0
	return 0
}
func SubDirectory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	SubDirectory__initFields(this)
	return 0
	return 0
}
func SubDirectory__new_0() int64 {
	SubDirectory__clinit()
	var this int64 = jnew(jcid_SubDirectory, jsize_SubDirectory)
	_ = this
	SubDirectory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SubDirectory__m_search_2__pOO(this int64, p_fileFilter int64, p_file int64) int64 {
	var l_fileFilter int64 = p_fileFilter
	_ = l_fileFilter
	var l_file int64 = p_file
	_ = l_file
	return jm_search_3__hOOZ(SubDirectory__uget_directory(this), l_fileFilter, l_file, 1)
	return 0
	return 0
}
func SubDirectory__m_search_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	return jm_search_2__hOZ(SubDirectory__uget_directory(this), l_file, 1)
	return 0
	return 0
}
func SubDirectory__m_search_2__pSO(this int64, p_searchValue int64, p_file int64) int64 {
	var l_searchValue int64 = p_searchValue
	_ = l_searchValue
	var l_file int64 = p_file
	_ = l_file
	return jm_search_3__hSOZ(SubDirectory__uget_directory(this), l_searchValue, l_file, 1)
	return 0
	return 0
}
func SubDirectory__m_search_2__pIO(this int64, p_level int64, p_file int64) int64 {
	var l_level int64 = p_level
	_ = l_level
	var l_file int64 = p_file
	_ = l_file
	return jm_search_3__hIOZ(SubDirectory__uget_directory(this), l_level, l_file, 1)
	return 0
	return 0
}
func SubDirectory__s_toString_1__pO(p_files int64) int64 {
	SubDirectory__clinit()
	var l_files int64 = p_files
	_ = l_files
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_NEW_LINE int64 = jgetf_NEW_LINE(CommonSeps__s_getInstance_0())
	_ = l_NEW_LINE
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_files)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68567 bool = true
		_ = jfirst_N68567
		for {
			if (!jfirst_N68567) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68567 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_file int64 = jm_get_1__hI(l_files, l_index)
			_ = l_file
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_file))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_NEW_LINE)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}

