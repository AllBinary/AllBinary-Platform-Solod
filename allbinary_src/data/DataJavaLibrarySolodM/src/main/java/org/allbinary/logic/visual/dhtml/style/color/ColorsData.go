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
// jclass ColorsData extends Object
// jfield ColorsData NAME
var ColorsData__sinit int64 = 0
var ColorsData__sv_instance int64 = 0
func ColorsData__sget_instance() int64 {
	ColorsData__clinit()
	return ColorsData__sv_instance
	return 0
}
func ColorsData__sset_instance(v int64) int64 {
	ColorsData__clinit()
	ColorsData__sv_instance = v
	return v
	return 0
}
func ColorsData__clinit() int64 {
	if (ColorsData__sinit != 0) {
		return 0
	}
	ColorsData__sinit = 1
	Object__clinit()
	ColorsData__sv_instance = ColorsData__new_0()
	return 0
	return 0
}
func ColorsData__initFields(this int64) int64 {
	ColorsData__uset_NAME(this, jr_literal(&jls_a60907700e0c, "COLORS_NAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ColorsData__s_getInstance_0() int64 {
	ColorsData__clinit()
	return ColorsData__sget_instance()
	return 0
	return 0
}
func ColorsData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ColorsData__initFields(this)
	return 0
	return 0
}
func ColorsData__new_0() int64 {
	ColorsData__clinit()
	var this int64 = jnew(jcid_ColorsData, jsize_ColorsData)
	_ = this
	ColorsData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_a60907700e0c int64 = 0

