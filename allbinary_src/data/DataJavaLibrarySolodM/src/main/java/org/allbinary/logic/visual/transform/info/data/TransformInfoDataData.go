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
// jpackage org.allbinary.logic.visual.transform.info.data
// jclass TransformInfoDataData extends Object
// jfield TransformInfoDataData UNCRYPTED_EXTENSION ENCRYPTED_EXTENSION
var TransformInfoDataData__sinit int64 = 0
var TransformInfoDataData__sv_instance int64 = 0
func TransformInfoDataData__sget_instance() int64 {
	TransformInfoDataData__clinit()
	return TransformInfoDataData__sv_instance
	return 0
}
func TransformInfoDataData__sset_instance(v int64) int64 {
	TransformInfoDataData__clinit()
	TransformInfoDataData__sv_instance = v
	return v
	return 0
}
func TransformInfoDataData__clinit() int64 {
	if (TransformInfoDataData__sinit != 0) {
		return 0
	}
	TransformInfoDataData__sinit = 1
	Object__clinit()
	TransformInfoDataData__sv_instance = TransformInfoDataData__new_0()
	return 0
	return 0
}
func TransformInfoDataData__initFields(this int64) int64 {
	TransformInfoDataData__uset_UNCRYPTED_EXTENSION(this, jgetf_UNCRYPTED_EXTENSION(CommonDataFileStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	TransformInfoDataData__uset_ENCRYPTED_EXTENSION(this, jgetf_ENCRYPTED_EXTENSION(CommonDataFileStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoDataData__s_getInstance_0() int64 {
	TransformInfoDataData__clinit()
	return TransformInfoDataData__sget_instance()
	return 0
	return 0
}
func TransformInfoDataData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoDataData__initFields(this)
	return 0
	return 0
}
func TransformInfoDataData__new_0() int64 {
	TransformInfoDataData__clinit()
	var this int64 = jnew(jcid_TransformInfoDataData, jsize_TransformInfoDataData)
	_ = this
	TransformInfoDataData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

