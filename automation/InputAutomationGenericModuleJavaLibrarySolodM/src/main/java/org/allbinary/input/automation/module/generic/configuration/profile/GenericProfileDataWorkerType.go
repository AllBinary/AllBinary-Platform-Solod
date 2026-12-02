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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile
// jclass GenericProfileDataWorkerType extends Object implements GenericProfileDataWorkerTypeInterface
// jfield GenericProfileDataWorkerType name
var GenericProfileDataWorkerType__sinit int64 = 0
var GenericProfileDataWorkerType__sv_hashMap int64 = 0
func GenericProfileDataWorkerType__sget_hashMap() int64 {
	GenericProfileDataWorkerType__clinit()
	return GenericProfileDataWorkerType__sv_hashMap
	return 0
}
func GenericProfileDataWorkerType__sset_hashMap(v int64) int64 {
	GenericProfileDataWorkerType__clinit()
	GenericProfileDataWorkerType__sv_hashMap = v
	return v
	return 0
}
var GenericProfileDataWorkerType__sv_SAVED_CAPTURE int64 = 0
func GenericProfileDataWorkerType__sget_SAVED_CAPTURE() int64 {
	GenericProfileDataWorkerType__clinit()
	return GenericProfileDataWorkerType__sv_SAVED_CAPTURE
	return 0
}
func GenericProfileDataWorkerType__sset_SAVED_CAPTURE(v int64) int64 {
	GenericProfileDataWorkerType__clinit()
	GenericProfileDataWorkerType__sv_SAVED_CAPTURE = v
	return v
	return 0
}
var GenericProfileDataWorkerType__sv_SCREEN_CAPTURE int64 = 0
func GenericProfileDataWorkerType__sget_SCREEN_CAPTURE() int64 {
	GenericProfileDataWorkerType__clinit()
	return GenericProfileDataWorkerType__sv_SCREEN_CAPTURE
	return 0
}
func GenericProfileDataWorkerType__sset_SCREEN_CAPTURE(v int64) int64 {
	GenericProfileDataWorkerType__clinit()
	GenericProfileDataWorkerType__sv_SCREEN_CAPTURE = v
	return v
	return 0
}
var GenericProfileDataWorkerType__sv_COMPARISON int64 = 0
func GenericProfileDataWorkerType__sget_COMPARISON() int64 {
	GenericProfileDataWorkerType__clinit()
	return GenericProfileDataWorkerType__sv_COMPARISON
	return 0
}
func GenericProfileDataWorkerType__sset_COMPARISON(v int64) int64 {
	GenericProfileDataWorkerType__clinit()
	GenericProfileDataWorkerType__sv_COMPARISON = v
	return v
	return 0
}
var GenericProfileDataWorkerType__sv_MOTION int64 = 0
func GenericProfileDataWorkerType__sget_MOTION() int64 {
	GenericProfileDataWorkerType__clinit()
	return GenericProfileDataWorkerType__sv_MOTION
	return 0
}
func GenericProfileDataWorkerType__sset_MOTION(v int64) int64 {
	GenericProfileDataWorkerType__clinit()
	GenericProfileDataWorkerType__sv_MOTION = v
	return v
	return 0
}
func GenericProfileDataWorkerType__clinit() int64 {
	if (GenericProfileDataWorkerType__sinit != 0) {
		return 0
	}
	GenericProfileDataWorkerType__sinit = 1
	Object__clinit()
	GenericProfileDataWorkerType__sv_hashMap = jm_createHashMap_0(StdUtil__s_getInstance_0())
	GenericProfileDataWorkerType__sv_SAVED_CAPTURE = SavedCaptureGenericProfileDataWorkerType__sget_SAVED_CAPTURE()
	GenericProfileDataWorkerType__sv_SCREEN_CAPTURE = GenericProfileDataWorkerType__new_1(jr_concat(jr_literal(&jls_3555b37a133e, "Screen "), jm_getName_0(InputImageType__sget_CAPTURE())))
	GenericProfileDataWorkerType__sv_COMPARISON = GenericProfileDataWorkerType__new_1(jm_getName_0(InputImageType__sget_COMPARISON()))
	GenericProfileDataWorkerType__sv_MOTION = GenericProfileDataWorkerType__new_1(jm_getName_0(InputImageType__sget_MOTION()))
	return 0
	return 0
}
func GenericProfileDataWorkerType__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileDataWorkerType__init_1(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileDataWorkerType__initFields(this)
	jm_setName_1__hS(this, l_name)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(GenericProfileDataWorkerType__sget_hashMap(), jm_getName_0(this), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileDataWorkerType__new_1(p_name int64) int64 {
	GenericProfileDataWorkerType__clinit()
	var this int64 = jnew(jcid_GenericProfileDataWorkerType, jsize_GenericProfileDataWorkerType)
	_ = this
	GenericProfileDataWorkerType__init_1(this, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileDataWorkerType__m_getName_0(this int64) int64 {
	return GenericProfileDataWorkerType__uget_name(this)
	return 0
	return 0
}
func GenericProfileDataWorkerType__m_setName_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	GenericProfileDataWorkerType__uset_name(this, l_name)
	return 0
	return 0
}
func GenericProfileDataWorkerType__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = ModDomHelper__s_createTextNode_3__hOSS(l_document, GenericProfileDataWorkerData__sget_NAME(), GenericProfileDataWorkerType__uget_name(this))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func GenericProfileDataWorkerType__m_toString_0(this int64) int64 {
	return jr_concat(jr_literal(&jls_8e1176fa9cee, "GenericProfileDataWorkerType: "), jm_getName_0(this))
	return 0
	return 0
}
func GenericProfileDataWorkerType__s_getInstance_1__pO(p_node int64) int64 {
	GenericProfileDataWorkerType__clinit()
	var l_node int64 = p_node
	_ = l_node
	var l_name int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_node)
	_ = l_name
	if (jexc != 0) {
		return 0
	}
	return jm_get_1__hS(GenericProfileDataWorkerType__sget_hashMap(), l_name)
	return 0
	return 0
}
var jls_3555b37a133e int64 = 0
var jls_8e1176fa9cee int64 = 0

