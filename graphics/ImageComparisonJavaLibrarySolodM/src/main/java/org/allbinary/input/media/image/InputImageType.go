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
// jpackage org.allbinary.input.media.image
// jclass InputImageType extends Object
// jfield InputImageType name index
var InputImageType__sinit int64 = 0
var InputImageType__sv_hashMap int64 = 0
func InputImageType__sget_hashMap() int64 {
	InputImageType__clinit()
	return InputImageType__sv_hashMap
	return 0
}
func InputImageType__sset_hashMap(v int64) int64 {
	InputImageType__clinit()
	InputImageType__sv_hashMap = v
	return v
	return 0
}
var InputImageType__sv_TYPE_VECTOR int64 = 0
func InputImageType__sget_TYPE_VECTOR() int64 {
	InputImageType__clinit()
	return InputImageType__sv_TYPE_VECTOR
	return 0
}
func InputImageType__sset_TYPE_VECTOR(v int64) int64 {
	InputImageType__clinit()
	InputImageType__sv_TYPE_VECTOR = v
	return v
	return 0
}
var InputImageType__sv_CAPTURE int64 = 0
func InputImageType__sget_CAPTURE() int64 {
	InputImageType__clinit()
	return InputImageType__sv_CAPTURE
	return 0
}
func InputImageType__sset_CAPTURE(v int64) int64 {
	InputImageType__clinit()
	InputImageType__sv_CAPTURE = v
	return v
	return 0
}
var InputImageType__sv_COMPARISON int64 = 0
func InputImageType__sget_COMPARISON() int64 {
	InputImageType__clinit()
	return InputImageType__sv_COMPARISON
	return 0
}
func InputImageType__sset_COMPARISON(v int64) int64 {
	InputImageType__clinit()
	InputImageType__sv_COMPARISON = v
	return v
	return 0
}
var InputImageType__sv_MOTION int64 = 0
func InputImageType__sget_MOTION() int64 {
	InputImageType__clinit()
	return InputImageType__sv_MOTION
	return 0
}
func InputImageType__sset_MOTION(v int64) int64 {
	InputImageType__clinit()
	InputImageType__sv_MOTION = v
	return v
	return 0
}
func InputImageType__clinit() int64 {
	if (InputImageType__sinit != 0) {
		return 0
	}
	InputImageType__sinit = 1
	Object__clinit()
	InputImageType__sv_hashMap = jm_createHashMap_0(StdUtil__s_getInstance_0())
	InputImageType__sv_TYPE_VECTOR = BasicArrayListD__new_0()
	InputImageType__sv_CAPTURE = InputImageType__new_2(jr_literal(&jls_63ae8ae4d84f, "Capture"), 0)
	InputImageType__sv_COMPARISON = InputImageType__new_2(jr_literal(&jls_dd00b3109fa4, "Comparison"), 1)
	InputImageType__sv_MOTION = InputImageType__new_2(jr_literal(&jls_b1ec4d3e513a, "Motion"), 2)
	return 0
	return 0
}
func InputImageType__initFields(this int64) int64 {
	return 0
	return 0
}
func InputImageType__init_2(this int64, p_name int64, p_index int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_index int64 = p_index
	_ = l_index
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputImageType__initFields(this)
	InputImageType__uset_name(this, l_name)
	InputImageType__uset_index(this, l_index)
	jm_add_1__hO(InputImageType__sget_TYPE_VECTOR(), this)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(InputImageType__sget_hashMap(), jm_getName_0(this), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputImageType__new_2(p_name int64, p_index int64) int64 {
	InputImageType__clinit()
	var this int64 = jnew(jcid_InputImageType, jsize_InputImageType)
	_ = this
	InputImageType__init_2(this, p_name, p_index)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputImageType__m_toString_0(this int64) int64 {
	return jr_concat(jr_literal(&jls_17ae6a593791, "ImageType: "), jm_getName_0(this))
	return 0
	return 0
}
func InputImageType__m_getName_0(this int64) int64 {
	return InputImageType__uget_name(this)
	return 0
	return 0
}
func InputImageType__s_getInstance_1__pS(p_imageTypeString int64) int64 {
	InputImageType__clinit()
	var l_imageTypeString int64 = p_imageTypeString
	_ = l_imageTypeString
	return jm_get_1__hS(InputImageType__sget_hashMap(), l_imageTypeString)
	return 0
	return 0
}
func InputImageType__s_getAllAsVector_0() int64 {
	InputImageType__clinit()
	return InputImageType__sget_TYPE_VECTOR()
	return 0
	return 0
}
func InputImageType__m_getIndex_0(this int64) int64 {
	return InputImageType__uget_index(this)
	return 0
	return 0
}
var jls_63ae8ae4d84f int64 = 0
var jls_dd00b3109fa4 int64 = 0
var jls_b1ec4d3e513a int64 = 0
var jls_17ae6a593791 int64 = 0

