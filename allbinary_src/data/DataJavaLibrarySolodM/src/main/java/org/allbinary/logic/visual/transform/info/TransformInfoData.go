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
// jclass TransformInfoData extends Object
// jfield TransformInfoData PARENT MAPPED NAME DESCRIPTION CATEGORY OBJECTFILENAME OBJECT OBJECTCONFIGFILENAME OBJECTCONFIG TEMPLATEFILENAME TEMPLATE DATAFILENAME DATA LABEL OWNER PARTIAL
var TransformInfoData__sinit int64 = 0
var TransformInfoData__sv_instance int64 = 0
func TransformInfoData__sget_instance() int64 {
	TransformInfoData__clinit()
	return TransformInfoData__sv_instance
	return 0
}
func TransformInfoData__sset_instance(v int64) int64 {
	TransformInfoData__clinit()
	TransformInfoData__sv_instance = v
	return v
	return 0
}
func TransformInfoData__clinit() int64 {
	if (TransformInfoData__sinit != 0) {
		return 0
	}
	TransformInfoData__sinit = 1
	Object__clinit()
	TransformInfoData__sv_instance = TransformInfoData__new_0()
	return 0
	return 0
}
func TransformInfoData__initFields(this int64) int64 {
	TransformInfoData__uset_PARENT(this, jr_literal(&jls_2bce64e3562a, "TRANSFORM_INFO_PARENT"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_MAPPED(this, jr_literal(&jls_e26c48ba9f63, "TRANSFORM_INFO_MAPPED"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_NAME(this, jr_literal(&jls_87091886bc4d, "TRANSFORM_INFO_NAME"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_DESCRIPTION(this, jr_literal(&jls_0755d93e0091, "TRANSFORM_INFO_DESCRIPTION"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_CATEGORY(this, jr_literal(&jls_ca6925a93bef, "TRANSFORM_INFO_CATEGORY"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_OBJECTFILENAME(this, jr_literal(&jls_f6f1e9bbe4e7, "TRANSFORM_INFO_OBJECTFILENAME"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_OBJECT(this, jr_literal(&jls_fa50fc72beab, "TRANSFORM_INFO_OBJECT"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_OBJECTCONFIGFILENAME(this, jr_literal(&jls_a454d9f1f869, "TRANSFORM_INFO_OBJECTCONFIGFILENAME"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_OBJECTCONFIG(this, jr_literal(&jls_6a80776005a0, "TRANSFORM_INFO_OBJECTCONFIG"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_TEMPLATEFILENAME(this, jr_literal(&jls_d072d4e1315f, "TRANSFORM_INFO_TEMPLATEFILENAME"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_TEMPLATE(this, jr_literal(&jls_276906d8704c, "TRANSFORM_INFO_TEMPLATE"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_DATAFILENAME(this, jr_literal(&jls_5eff622712e5, "TRANSFORM_INFO_DATAFILENAME"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_DATA(this, jr_literal(&jls_e821c0ef1e03, "TRANSFORM_INFO_DATA"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_LABEL(this, jr_literal(&jls_e787f7dbe0f8, "TRANSFORM_INFO_LABEL"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_OWNER(this, jr_concat(jr_literal(&jls_e0a5afc7bed8, "OWNER_"), TransformInfoData__uget_NAME(this)))
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__uset_PARTIAL(this, jr_concat(jr_literal(&jls_163b75dd084b, "PARTIAL_"), TransformInfoData__uget_NAME(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoData__s_getInstance_0() int64 {
	TransformInfoData__clinit()
	return TransformInfoData__sget_instance()
	return 0
	return 0
}
func TransformInfoData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoData__initFields(this)
	return 0
	return 0
}
func TransformInfoData__new_0() int64 {
	TransformInfoData__clinit()
	var this int64 = jnew(jcid_TransformInfoData, jsize_TransformInfoData)
	_ = this
	TransformInfoData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_2bce64e3562a int64 = 0
var jls_e26c48ba9f63 int64 = 0
var jls_87091886bc4d int64 = 0
var jls_0755d93e0091 int64 = 0
var jls_ca6925a93bef int64 = 0
var jls_f6f1e9bbe4e7 int64 = 0
var jls_fa50fc72beab int64 = 0
var jls_a454d9f1f869 int64 = 0
var jls_6a80776005a0 int64 = 0
var jls_d072d4e1315f int64 = 0
var jls_276906d8704c int64 = 0
var jls_5eff622712e5 int64 = 0
var jls_e821c0ef1e03 int64 = 0
var jls_e787f7dbe0f8 int64 = 0
var jls_e0a5afc7bed8 int64 = 0
var jls_163b75dd084b int64 = 0

