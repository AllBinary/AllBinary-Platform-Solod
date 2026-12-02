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
// jclass TransformInfosData extends Object
// jfield TransformInfosData NAME GROUP ALL PREVIEW SMALL_PREVIEW
var TransformInfosData__sinit int64 = 0
var TransformInfosData__sv_instance int64 = 0
func TransformInfosData__sget_instance() int64 {
	TransformInfosData__clinit()
	return TransformInfosData__sv_instance
	return 0
}
func TransformInfosData__sset_instance(v int64) int64 {
	TransformInfosData__clinit()
	TransformInfosData__sv_instance = v
	return v
	return 0
}
func TransformInfosData__clinit() int64 {
	if (TransformInfosData__sinit != 0) {
		return 0
	}
	TransformInfosData__sinit = 1
	Object__clinit()
	TransformInfosData__sv_instance = TransformInfosData__new_0()
	return 0
	return 0
}
func TransformInfosData__initFields(this int64) int64 {
	TransformInfosData__uset_NAME(this, jr_literal(&jls_d44cad4bcf08, "TRANSFORM_INFOS_NAME"))
	if (jexc != 0) {
		return 0
	}
	TransformInfosData__uset_GROUP(this, jr_literal(&jls_1ce48ed3d3f0, "TRANSFORM_INFOS_GROUP"))
	if (jexc != 0) {
		return 0
	}
	TransformInfosData__uset_ALL(this, jr_literal(&jls_4043ea822e7b, "TRANSFORM_INFOS_ALL"))
	if (jexc != 0) {
		return 0
	}
	TransformInfosData__uset_PREVIEW(this, jr_literal(&jls_e43faf74ba15, "TRANSFORM_INFOS_PREVIEW"))
	if (jexc != 0) {
		return 0
	}
	TransformInfosData__uset_SMALL_PREVIEW(this, jr_literal(&jls_3edfa7ad86ca, "TRANSFORM_INFOS_SMALL_PREVIEW"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfosData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfosData__initFields(this)
	return 0
	return 0
}
func TransformInfosData__new_0() int64 {
	TransformInfosData__clinit()
	var this int64 = jnew(jcid_TransformInfosData, jsize_TransformInfosData)
	_ = this
	TransformInfosData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfosData__s_getInstance_0() int64 {
	TransformInfosData__clinit()
	return TransformInfosData__sget_instance()
	return 0
	return 0
}
var jls_d44cad4bcf08 int64 = 0
var jls_1ce48ed3d3f0 int64 = 0
var jls_4043ea822e7b int64 = 0
var jls_e43faf74ba15 int64 = 0
var jls_3edfa7ad86ca int64 = 0

