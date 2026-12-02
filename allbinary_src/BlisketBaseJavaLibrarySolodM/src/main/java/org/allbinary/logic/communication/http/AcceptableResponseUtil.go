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
// jpackage org.allbinary.logic.communication.http
// jclass AcceptableResponseUtil extends Object
// jfield AcceptableResponseUtil candidateVector tagNameVector
var AcceptableResponseUtil__sinit int64 = 0
var AcceptableResponseUtil__sv_instance int64 = 0
func AcceptableResponseUtil__sget_instance() int64 {
	AcceptableResponseUtil__clinit()
	return AcceptableResponseUtil__sv_instance
	return 0
}
func AcceptableResponseUtil__sset_instance(v int64) int64 {
	AcceptableResponseUtil__clinit()
	AcceptableResponseUtil__sv_instance = v
	return v
	return 0
}
func AcceptableResponseUtil__clinit() int64 {
	if (AcceptableResponseUtil__sinit != 0) {
		return 0
	}
	AcceptableResponseUtil__sinit = 1
	Object__clinit()
	AcceptableResponseUtil__sv_instance = AcceptableResponseUtil__new_0()
	jm_hashCode_1__hU(TsUtil__s_getInstance_0(), jgetf_HTML(AcceptableResponseFactory__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AcceptableResponseUtil__initFields(this int64) int64 {
	AcceptableResponseUtil__uset_candidateVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	AcceptableResponseUtil__uset_tagNameVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AcceptableResponseUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AcceptableResponseUtil__initFields(this)
	return 0
}
func AcceptableResponseUtil__new_0() int64 {
	AcceptableResponseUtil__clinit()
	var this int64 = jnew(jcid_AcceptableResponseUtil, jsize_AcceptableResponseUtil)
	_ = this
	AcceptableResponseUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AcceptableResponseUtil__s_getInstance_0() int64 {
	AcceptableResponseUtil__clinit()
	return AcceptableResponseUtil__sget_instance()
	return 0
	return 0
}
func AcceptableResponseUtil__m_get_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(AcceptableResponseUtil__uget_candidateVector(this), l_index)
	return 0
	return 0
}
func AcceptableResponseUtil__m_getTagName_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(AcceptableResponseUtil__uget_tagNameVector(this), l_index)
	return 0
	return 0
}
func AcceptableResponseUtil__m_size_0(this int64) int64 {
	return jm_size_0(AcceptableResponseUtil__uget_candidateVector(this))
	return 0
	return 0
}

