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
// jpackage org.allbinary.logic.system.loader
// jclass NativeLibraryClassLoader extends ClassLoader
// jfield NativeLibraryClassLoader message
var NativeLibraryClassLoader__sinit int64 = 0
func NativeLibraryClassLoader__clinit() int64 {
	if (NativeLibraryClassLoader__sinit != 0) {
		return 0
	}
	NativeLibraryClassLoader__sinit = 1
	ClassLoader__clinit()
	return 0
	return 0
}
func NativeLibraryClassLoader__initFields(this int64) int64 {
	NativeLibraryClassLoader__uset_message(this, jr_literal(&jls_3b86c6c2558e, "This Class Loader Does Not Load Classes - Only For Loading and Unloading of Native Libraries"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NativeLibraryClassLoader__init_1(this int64, p_parent int64) int64 {
	var l_parent int64 = p_parent
	_ = l_parent
	ClassLoader__init_1(this, l_parent)
	if (jexc != 0) {
		return 0
	}
	NativeLibraryClassLoader__initFields(this)
	return 0
	return 0
}
func NativeLibraryClassLoader__new_1(p_parent int64) int64 {
	NativeLibraryClassLoader__clinit()
	var this int64 = jnew(jcid_NativeLibraryClassLoader, jsize_NativeLibraryClassLoader)
	_ = this
	NativeLibraryClassLoader__init_1(this, p_parent)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_3b86c6c2558e int64 = 0

