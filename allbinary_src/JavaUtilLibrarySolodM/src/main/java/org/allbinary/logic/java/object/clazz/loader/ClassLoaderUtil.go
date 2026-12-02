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
// jpackage org.allbinary.logic.java.anyType.clazz.loader
// jclass ClassLoaderUtil extends Object
var ClassLoaderUtil__sinit int64 = 0
func ClassLoaderUtil__clinit() int64 {
	if (ClassLoaderUtil__sinit != 0) {
		return 0
	}
	ClassLoaderUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ClassLoaderUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func ClassLoaderUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ClassLoaderUtil__initFields(this)
	return 0
	return 0
}
func ClassLoaderUtil__new_0() int64 {
	ClassLoaderUtil__clinit()
	var this int64 = jnew(jcid_ClassLoaderUtil, jsize_ClassLoaderUtil)
	_ = this
	ClassLoaderUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ClassLoaderUtil__s_getName_1__pO(p_anyType int64) int64 {
	ClassLoaderUtil__clinit()
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_classLoader int64 = jm_getClassLoader_0(jr_classNameOf(l_anyType))
	_ = l_classLoader
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_classLoader != 0))) {
		return jr_concat(jr_literal(&jls_7972029979c6, "ClassLoader: "), jr_classNameOf(l_classLoader))
	}
	jthrow(Exception__new_1(jr_literal(&jls_aa64f900b5d5, "Unable to get ClassLoader")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_7972029979c6 int64 = 0
var jls_aa64f900b5d5 int64 = 0

