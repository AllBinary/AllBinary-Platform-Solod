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
// jclass NativeLibraryHelperWrapper extends Object
// jfield NativeLibraryHelperWrapper libraryName loader anyType
var NativeLibraryHelperWrapper__sinit int64 = 0
func NativeLibraryHelperWrapper__clinit() int64 {
	if (NativeLibraryHelperWrapper__sinit != 0) {
		return 0
	}
	NativeLibraryHelperWrapper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func NativeLibraryHelperWrapper__initFields(this int64) int64 {
	return 0
	return 0
}
func NativeLibraryHelperWrapper__init_1(this int64, p_libraryName int64) int64 {
	var l_libraryName int64 = p_libraryName
	_ = l_libraryName
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	NativeLibraryHelperWrapper__initFields(this)
	jm_setLibraryName_1__hS(this, l_libraryName)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NativeLibraryHelperWrapper__new_1(p_libraryName int64) int64 {
	NativeLibraryHelperWrapper__clinit()
	var this int64 = jnew(jcid_NativeLibraryHelperWrapper, jsize_NativeLibraryHelperWrapper)
	_ = this
	NativeLibraryHelperWrapper__init_1(this, p_libraryName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NativeLibraryHelperWrapper__m_load_0(this int64) int64 {
	var l_params int64 = jr_newArray(1)
	_ = l_params
	if (jexc != 0) {
		return 0
	}
	jr_aset(l_params, 0, jm_getLibraryName_0(this))
	if (jexc != 0) {
		return 0
	}
	var l_classes int64 = jr_newArray(1)
	_ = l_classes
	if (jexc != 0) {
		return 0
	}
	jr_aset(l_classes, 0, jr_classNameOf(jm_getLibraryName_0(this)))
	if (jexc != 0) {
		return 0
	}
	NativeLibraryHelperWrapper__uset_loader(this, NativeLibraryClassLoader__new_1(jm_getClassLoader_0(jr_classNameOf(this))))
	if (jexc != 0) {
		return 0
	}
	var l_myClass int64 = jm_loadClass_1__hS(NativeLibraryHelperWrapper__uget_loader(this), jr_literal(&jls_157cb04d2dcb, "dynamic.NativeLibraryHelper"))
	_ = l_myClass
	if (jexc != 0) {
		return 0
	}
	var l_constructor int64 = jm_getConstructor_1__hA(l_myClass, l_classes)
	_ = l_constructor
	if (jexc != 0) {
		return 0
	}
	NativeLibraryHelperWrapper__uset_anyType(this, jm_newInstance_1__hA(l_constructor, l_params))
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_method int64 = jm_getMethod_2__hSN(jr_classNameOf(NativeLibraryHelperWrapper__uget_anyType(this)), jgetf_LOAD(l_commonStrings), 0)
	_ = l_method
	if (jexc != 0) {
		return 0
	}
	jm_invoke_2__hON(l_method, NativeLibraryHelperWrapper__uget_anyType(this), 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NativeLibraryHelperWrapper__m_unload_0(this int64) int64 {
	NativeLibraryHelperWrapper__uset_anyType(this, 0)
	NativeLibraryHelperWrapper__uset_loader(this, 0)
	System__s_gc_0()
	if (jexc != 0) {
		return 0
	}
	System__s_gc_0()
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NativeLibraryHelperWrapper__m_toString_0(this int64) int64 {
	return jr_concat(jr_literal(&jls_55c014ceffab, "Library: "), jr_strOf(jm_getLibraryName_0(this)))
	return 0
	return 0
}
func NativeLibraryHelperWrapper__m_getLibraryName_0(this int64) int64 {
	return NativeLibraryHelperWrapper__uget_libraryName(this)
	return 0
	return 0
}
func NativeLibraryHelperWrapper__m_setLibraryName_1__pS(this int64, p_libraryName int64) int64 {
	var l_libraryName int64 = p_libraryName
	_ = l_libraryName
	NativeLibraryHelperWrapper__uset_libraryName(this, l_libraryName)
	return 0
	return 0
}
var jls_157cb04d2dcb int64 = 0
var jls_55c014ceffab int64 = 0

