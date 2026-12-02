//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2002 AllBinary 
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
// jclass DirectoryFileVisitor extends Object implements VisitorInterface FileFilter
var DirectoryFileVisitor__sinit int64 = 0
func DirectoryFileVisitor__clinit() int64 {
	if (DirectoryFileVisitor__sinit != 0) {
		return 0
	}
	DirectoryFileVisitor__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DirectoryFileVisitor__initFields(this int64) int64 {
	return 0
	return 0
}
func DirectoryFileVisitor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DirectoryFileVisitor__initFields(this)
	return 0
	return 0
}
func DirectoryFileVisitor__new_0() int64 {
	DirectoryFileVisitor__clinit()
	var this int64 = jnew(jcid_DirectoryFileVisitor, jsize_DirectoryFileVisitor)
	_ = this
	DirectoryFileVisitor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DirectoryFileVisitor__m_accept_1__pO(this int64, p_arg0 int64) int64 {
	var l_arg0 int64 = p_arg0
	_ = l_arg0
	return jm_booleanValue_0((jm_visit_1__hO(this, l_arg0)))
	return 0
	return 0
}
func DirectoryFileVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_file int64 = l_anyType
	_ = l_file
	var l_index int64 = 1
	_ = l_index
	var l_aFile int64 = jm_getParentFile_0(l_file)
	_ = l_aFile
	if (jexc != 0) {
		return 0
	}
	for jt(jb(((jasg(&l_aFile, jm_getParentFile_0(l_aFile))) != 0))) {
		l_index = ji((l_index + 1))
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jm_isDirectory_0(l_file)) && jt(jb((l_index < 5)))))) {
		return 1
	}
	return 0
	return 0
	return 0
}

