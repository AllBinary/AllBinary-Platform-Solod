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
// jpackage org.allbinary.logic.visual.transform.template.customizer.hedges.heading
// jclass HeadingData extends Object
var HeadingData__sinit int64 = 0
var HeadingData__sv_NAME int64 = 0
func HeadingData__sget_NAME() int64 {
	HeadingData__clinit()
	return HeadingData__sv_NAME
	return 0
}
func HeadingData__sset_NAME(v int64) int64 {
	HeadingData__clinit()
	HeadingData__sv_NAME = v
	return v
	return 0
}
func HeadingData__clinit() int64 {
	if (HeadingData__sinit != 0) {
		return 0
	}
	HeadingData__sinit = 1
	Object__clinit()
	HeadingData__sv_NAME = jr_literal(&jls_ccf7ef651131, "HEADER_NAME")
	return 0
	return 0
}
func HeadingData__initFields(this int64) int64 {
	return 0
	return 0
}
func HeadingData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HeadingData__initFields(this)
	return 0
	return 0
}
func HeadingData__new_0() int64 {
	HeadingData__clinit()
	var this int64 = jnew(jcid_HeadingData, jsize_HeadingData)
	_ = this
	HeadingData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_ccf7ef651131 int64 = 0

