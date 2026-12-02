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
// jpackage org.allbinary.logic.visual.dhtml.style.color
// jclass ColorData extends Object
// jfield ColorData NAME
var ColorData__sinit int64 = 0
var ColorData__sv_instance int64 = 0
func ColorData__sget_instance() int64 {
	ColorData__clinit()
	return ColorData__sv_instance
	return 0
}
func ColorData__sset_instance(v int64) int64 {
	ColorData__clinit()
	ColorData__sv_instance = v
	return v
	return 0
}
func ColorData__clinit() int64 {
	if (ColorData__sinit != 0) {
		return 0
	}
	ColorData__sinit = 1
	Object__clinit()
	ColorData__sv_instance = ColorData__new_0()
	return 0
	return 0
}
func ColorData__initFields(this int64) int64 {
	ColorData__uset_NAME(this, jr_literal(&jls_1462158cc72e, "COLOR_NAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ColorData__s_getInstance_0() int64 {
	ColorData__clinit()
	return ColorData__sget_instance()
	return 0
	return 0
}
func ColorData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ColorData__initFields(this)
	return 0
	return 0
}
func ColorData__new_0() int64 {
	ColorData__clinit()
	var this int64 = jnew(jcid_ColorData, jsize_ColorData)
	_ = this
	ColorData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_1462158cc72e int64 = 0

