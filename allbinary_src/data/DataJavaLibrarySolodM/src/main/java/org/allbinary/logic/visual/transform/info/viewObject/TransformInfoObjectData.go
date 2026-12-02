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
// jpackage org.allbinary.logic.visual.transform.info.viewObject
// jclass TransformInfoObjectData extends Object
// jfield TransformInfoObjectData UNCRYPTED_EXTENSION ENCRYPTED_EXTENSION
var TransformInfoObjectData__sinit int64 = 0
var TransformInfoObjectData__sv_instance int64 = 0
func TransformInfoObjectData__sget_instance() int64 {
	TransformInfoObjectData__clinit()
	return TransformInfoObjectData__sv_instance
	return 0
}
func TransformInfoObjectData__sset_instance(v int64) int64 {
	TransformInfoObjectData__clinit()
	TransformInfoObjectData__sv_instance = v
	return v
	return 0
}
func TransformInfoObjectData__clinit() int64 {
	if (TransformInfoObjectData__sinit != 0) {
		return 0
	}
	TransformInfoObjectData__sinit = 1
	Object__clinit()
	TransformInfoObjectData__sv_instance = TransformInfoObjectData__new_0()
	return 0
	return 0
}
func TransformInfoObjectData__initFields(this int64) int64 {
	TransformInfoObjectData__uset_UNCRYPTED_EXTENSION(this, jr_literal(&jls_0cd7ee729077, "class"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoObjectData__uset_ENCRYPTED_EXTENSION(this, jr_literal(&jls_d8340dda40e5, "abw"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoObjectData__s_getInstance_0() int64 {
	TransformInfoObjectData__clinit()
	return TransformInfoObjectData__sget_instance()
	return 0
	return 0
}
func TransformInfoObjectData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoObjectData__initFields(this)
	return 0
	return 0
}
func TransformInfoObjectData__new_0() int64 {
	TransformInfoObjectData__clinit()
	var this int64 = jnew(jcid_TransformInfoObjectData, jsize_TransformInfoObjectData)
	_ = this
	TransformInfoObjectData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_0cd7ee729077 int64 = 0
var jls_d8340dda40e5 int64 = 0

