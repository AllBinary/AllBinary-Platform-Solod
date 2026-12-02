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
// jclass CssPropertyValueData extends Object
// jfield CssPropertyValueData NAME
var CssPropertyValueData__sinit int64 = 0
var CssPropertyValueData__sv_instance int64 = 0
func CssPropertyValueData__sget_instance() int64 {
	CssPropertyValueData__clinit()
	return CssPropertyValueData__sv_instance
	return 0
}
func CssPropertyValueData__sset_instance(v int64) int64 {
	CssPropertyValueData__clinit()
	CssPropertyValueData__sv_instance = v
	return v
	return 0
}
func CssPropertyValueData__clinit() int64 {
	if (CssPropertyValueData__sinit != 0) {
		return 0
	}
	CssPropertyValueData__sinit = 1
	Object__clinit()
	CssPropertyValueData__sv_instance = CssPropertyValueData__new_0()
	return 0
	return 0
}
func CssPropertyValueData__initFields(this int64) int64 {
	CssPropertyValueData__uset_NAME(this, jr_literal(&jls_f02b61188aaf, "CSS_PROPERTY_VALUE"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssPropertyValueData__s_getInstance_0() int64 {
	CssPropertyValueData__clinit()
	return CssPropertyValueData__sget_instance()
	return 0
	return 0
}
func CssPropertyValueData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssPropertyValueData__initFields(this)
	return 0
	return 0
}
func CssPropertyValueData__new_0() int64 {
	CssPropertyValueData__clinit()
	var this int64 = jnew(jcid_CssPropertyValueData, jsize_CssPropertyValueData)
	_ = this
	CssPropertyValueData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_f02b61188aaf int64 = 0

