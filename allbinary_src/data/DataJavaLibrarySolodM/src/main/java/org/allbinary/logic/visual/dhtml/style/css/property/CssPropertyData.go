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
// jpackage org.allbinary.logic.visual.dhtml.style.css.property
// jclass CssPropertyData extends Object
// jfield CssPropertyData NAME VALUES
var CssPropertyData__sinit int64 = 0
var CssPropertyData__sv_instance int64 = 0
func CssPropertyData__sget_instance() int64 {
	CssPropertyData__clinit()
	return CssPropertyData__sv_instance
	return 0
}
func CssPropertyData__sset_instance(v int64) int64 {
	CssPropertyData__clinit()
	CssPropertyData__sv_instance = v
	return v
	return 0
}
func CssPropertyData__clinit() int64 {
	if (CssPropertyData__sinit != 0) {
		return 0
	}
	CssPropertyData__sinit = 1
	Object__clinit()
	CssPropertyData__sv_instance = CssPropertyData__new_0()
	return 0
	return 0
}
func CssPropertyData__initFields(this int64) int64 {
	CssPropertyData__uset_NAME(this, jr_literal(&jls_62a7ea33f502, "CSS_PROPERTY_NAME"))
	if (jexc != 0) {
		return 0
	}
	CssPropertyData__uset_VALUES(this, jr_literal(&jls_2158bad77f68, "CSS_PROPERTY_VALUES"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssPropertyData__s_getInstance_0() int64 {
	CssPropertyData__clinit()
	return CssPropertyData__sget_instance()
	return 0
	return 0
}
func CssPropertyData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssPropertyData__initFields(this)
	return 0
	return 0
}
func CssPropertyData__new_0() int64 {
	CssPropertyData__clinit()
	var this int64 = jnew(jcid_CssPropertyData, jsize_CssPropertyData)
	_ = this
	CssPropertyData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_62a7ea33f502 int64 = 0
var jls_2158bad77f68 int64 = 0

