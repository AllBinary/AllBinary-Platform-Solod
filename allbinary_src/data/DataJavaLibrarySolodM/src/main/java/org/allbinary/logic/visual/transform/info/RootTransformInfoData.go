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
// jpackage org.allbinary.logic.visual.transform.info
// jclass RootTransformInfoData extends Object
var RootTransformInfoData__sinit int64 = 0
var RootTransformInfoData__sv_NAME int64 = 0
func RootTransformInfoData__sget_NAME() int64 {
	RootTransformInfoData__clinit()
	return RootTransformInfoData__sv_NAME
	return 0
}
func RootTransformInfoData__sset_NAME(v int64) int64 {
	RootTransformInfoData__clinit()
	RootTransformInfoData__sv_NAME = v
	return v
	return 0
}
func RootTransformInfoData__clinit() int64 {
	if (RootTransformInfoData__sinit != 0) {
		return 0
	}
	RootTransformInfoData__sinit = 1
	Object__clinit()
	RootTransformInfoData__sv_NAME = jr_literal(&jls_738c6766c57c, "ROOT_TRANSFORM_INFO_NAME")
	return 0
	return 0
}
func RootTransformInfoData__initFields(this int64) int64 {
	return 0
	return 0
}
func RootTransformInfoData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RootTransformInfoData__initFields(this)
	return 0
	return 0
}
func RootTransformInfoData__new_0() int64 {
	RootTransformInfoData__clinit()
	var this int64 = jnew(jcid_RootTransformInfoData, jsize_RootTransformInfoData)
	_ = this
	RootTransformInfoData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_738c6766c57c int64 = 0

