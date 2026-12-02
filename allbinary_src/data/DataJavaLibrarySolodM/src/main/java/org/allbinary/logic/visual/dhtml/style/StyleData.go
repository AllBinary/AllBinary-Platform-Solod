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
// jpackage org.allbinary.logic.visual.dhtml.style
// jclass StyleData extends Object
// jfield StyleData NAME NAMEMAXLEN
var StyleData__sinit int64 = 0
var StyleData__sv_instance int64 = 0
func StyleData__sget_instance() int64 {
	StyleData__clinit()
	return StyleData__sv_instance
	return 0
}
func StyleData__sset_instance(v int64) int64 {
	StyleData__clinit()
	StyleData__sv_instance = v
	return v
	return 0
}
func StyleData__clinit() int64 {
	if (StyleData__sinit != 0) {
		return 0
	}
	StyleData__sinit = 1
	Object__clinit()
	StyleData__sv_instance = StyleData__new_0()
	return 0
	return 0
}
func StyleData__initFields(this int64) int64 {
	StyleData__uset_NAME(this, jr_literal(&jls_000d48da1761, "STYLE_NAME"))
	if (jexc != 0) {
		return 0
	}
	StyleData__uset_NAMEMAXLEN(this, 255)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StyleData__s_getInstance_0() int64 {
	StyleData__clinit()
	return StyleData__sget_instance()
	return 0
	return 0
}
func StyleData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StyleData__initFields(this)
	return 0
	return 0
}
func StyleData__new_0() int64 {
	StyleData__clinit()
	var this int64 = jnew(jcid_StyleData, jsize_StyleData)
	_ = this
	StyleData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_000d48da1761 int64 = 0

