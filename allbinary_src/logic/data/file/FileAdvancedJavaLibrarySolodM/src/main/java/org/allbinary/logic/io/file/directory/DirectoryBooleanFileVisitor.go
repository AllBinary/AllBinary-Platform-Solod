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
// jclass DirectoryBooleanFileVisitor extends Object implements VisitorInterface
var DirectoryBooleanFileVisitor__sinit int64 = 0
func DirectoryBooleanFileVisitor__clinit() int64 {
	if (DirectoryBooleanFileVisitor__sinit != 0) {
		return 0
	}
	DirectoryBooleanFileVisitor__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DirectoryBooleanFileVisitor__initFields(this int64) int64 {
	return 0
	return 0
}
func DirectoryBooleanFileVisitor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DirectoryBooleanFileVisitor__initFields(this)
	return 0
	return 0
}
func DirectoryBooleanFileVisitor__new_0() int64 {
	DirectoryBooleanFileVisitor__clinit()
	var this int64 = jnew(jcid_DirectoryBooleanFileVisitor, jsize_DirectoryBooleanFileVisitor)
	_ = this
	DirectoryBooleanFileVisitor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DirectoryBooleanFileVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	return jm_visit_1__hO(this, l_anyType)
	return 0
	return 0
}
func DirectoryBooleanFileVisitor__m_visit_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	if jt(jm_isDirectory_0(l_file)) {
		return 1
	}
	return 0
	return 0
	return 0
}

