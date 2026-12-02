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
// jpackage org.allbinary.logic.visual.transform.template.customizer.bodies
// jclass BodyData extends Object
// jfield BodyData NAME VIEWNAMEKEY MIN
var BodyData__sinit int64 = 0
var BodyData__sv_instance int64 = 0
func BodyData__sget_instance() int64 {
	BodyData__clinit()
	return BodyData__sv_instance
	return 0
}
func BodyData__sset_instance(v int64) int64 {
	BodyData__clinit()
	BodyData__sv_instance = v
	return v
	return 0
}
func BodyData__clinit() int64 {
	if (BodyData__sinit != 0) {
		return 0
	}
	BodyData__sinit = 1
	Object__clinit()
	BodyData__sv_instance = BodyData__new_0()
	return 0
	return 0
}
func BodyData__initFields(this int64) int64 {
	BodyData__uset_NAME(this, jr_literal(&jls_07d4b7f771a9, "BODY_NAME"))
	if (jexc != 0) {
		return 0
	}
	BodyData__uset_VIEWNAMEKEY(this, jr_literal(&jls_6da68a18b05b, "Body"))
	if (jexc != 0) {
		return 0
	}
	BodyData__uset_MIN(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BodyData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BodyData__initFields(this)
	return 0
	return 0
}
func BodyData__new_0() int64 {
	BodyData__clinit()
	var this int64 = jnew(jcid_BodyData, jsize_BodyData)
	_ = this
	BodyData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BodyData__s_getInstance_0() int64 {
	BodyData__clinit()
	return BodyData__sget_instance()
	return 0
	return 0
}
var jls_07d4b7f771a9 int64 = 0
var jls_6da68a18b05b int64 = 0

