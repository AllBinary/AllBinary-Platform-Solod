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
// jpackage org.allbinary.logic.control.crypt.jcehelper
// jclass KeySpecFactory extends Object
var KeySpecFactory__sinit int64 = 0
var KeySpecFactory__sv_DES int64 = 0
func KeySpecFactory__sget_DES() int64 {
	KeySpecFactory__clinit()
	return KeySpecFactory__sv_DES
	return 0
}
func KeySpecFactory__sset_DES(v int64) int64 {
	KeySpecFactory__clinit()
	KeySpecFactory__sv_DES = v
	return v
	return 0
}
var KeySpecFactory__sv_DESEDE int64 = 0
func KeySpecFactory__sget_DESEDE() int64 {
	KeySpecFactory__clinit()
	return KeySpecFactory__sv_DESEDE
	return 0
}
func KeySpecFactory__sset_DESEDE(v int64) int64 {
	KeySpecFactory__clinit()
	KeySpecFactory__sv_DESEDE = v
	return v
	return 0
}
func KeySpecFactory__clinit() int64 {
	if (KeySpecFactory__sinit != 0) {
		return 0
	}
	KeySpecFactory__sinit = 1
	Object__clinit()
	KeySpecFactory__sv_DES = jr_literal(&jls_69d62a1e6793, "DES")
	KeySpecFactory__sv_DESEDE = jr_literal(&jls_e67bd98a9469, "DESede")
	return 0
	return 0
}
func KeySpecFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func KeySpecFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeySpecFactory__initFields(this)
	return 0
	return 0
}
func KeySpecFactory__new_0() int64 {
	KeySpecFactory__clinit()
	var this int64 = jnew(jcid_KeySpecFactory, jsize_KeySpecFactory)
	_ = this
	KeySpecFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeySpecFactory__s_getInstance_2__pSA(p_algorithm int64, p_keyData int64) int64 {
	KeySpecFactory__clinit()
	var l_algorithm int64 = p_algorithm
	_ = l_algorithm
	var l_keyData int64 = p_keyData
	_ = l_keyData
	return 0
	return 0
	return 0
}
var jls_69d62a1e6793 int64 = 0
var jls_e67bd98a9469 int64 = 0

