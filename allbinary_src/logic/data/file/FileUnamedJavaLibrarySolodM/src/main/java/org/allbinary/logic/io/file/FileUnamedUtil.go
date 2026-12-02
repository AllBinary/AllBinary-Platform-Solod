//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.logic.io.file
// jclass FileUnamedUtil extends Object
// jfield FileUnamedUtil commonSeps
var FileUnamedUtil__sinit int64 = 0
var FileUnamedUtil__sv_instance int64 = 0
func FileUnamedUtil__sget_instance() int64 {
	FileUnamedUtil__clinit()
	return FileUnamedUtil__sv_instance
	return 0
}
func FileUnamedUtil__sset_instance(v int64) int64 {
	FileUnamedUtil__clinit()
	FileUnamedUtil__sv_instance = v
	return v
	return 0
}
func FileUnamedUtil__clinit() int64 {
	if (FileUnamedUtil__sinit != 0) {
		return 0
	}
	FileUnamedUtil__sinit = 1
	Object__clinit()
	FileUnamedUtil__sv_instance = FileUnamedUtil__new_0()
	return 0
	return 0
}
func FileUnamedUtil__initFields(this int64) int64 {
	FileUnamedUtil__uset_commonSeps(this, CommonSeps__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUnamedUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return FileUnamedUtil__initFields(this)
	return 0
}
func FileUnamedUtil__new_0() int64 {
	FileUnamedUtil__clinit()
	var this int64 = jnew(jcid_FileUnamedUtil, jsize_FileUnamedUtil)
	_ = this
	FileUnamedUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileUnamedUtil__s_getInstance_0() int64 {
	FileUnamedUtil__clinit()
	return FileUnamedUtil__sget_instance()
	return 0
	return 0
}
func FileUnamedUtil__m_process_1__pS(this int64, p_string int64) int64 {
	var l_string int64 = p_string
	_ = l_string
	var l_simplifiedString int64 = jm_toLowerCase_0(l_string)
	_ = l_simplifiedString
	if (jexc != 0) {
		return 0
	}
	l_simplifiedString = jm_replace_2__hSS(l_simplifiedString, jgetf_SPACE(FileUnamedUtil__uget_commonSeps(this)), jgetf_UNDERSCORE(FileUnamedUtil__uget_commonSeps(this)))
	if (jexc != 0) {
		return 0
	}
	l_simplifiedString = jm_replace_2__hSS(l_simplifiedString, jgetf_DASH(FileUnamedUtil__uget_commonSeps(this)), jgetf_UNDERSCORE(FileUnamedUtil__uget_commonSeps(this)))
	if (jexc != 0) {
		return 0
	}
	return l_simplifiedString
	return 0
	return 0
}

