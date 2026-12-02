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
// jclass AcceptableResponse extends Object
// jfield AcceptableResponse logUtil commonStrings
var AcceptableResponse__sinit int64 = 0
func AcceptableResponse__clinit() int64 {
	if (AcceptableResponse__sinit != 0) {
		return 0
	}
	AcceptableResponse__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AcceptableResponse__initFields(this int64) int64 {
	AcceptableResponse__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AcceptableResponse__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AcceptableResponse__init_3(this int64, p_candidate int64, p_tagName int64, p_index int64) int64 {
	var l_candidate int64 = p_candidate
	_ = l_candidate
	var l_tagName int64 = p_tagName
	_ = l_tagName
	var l_index int64 = p_index
	_ = l_index
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AcceptableResponse__initFields(this)
	jm_putF_3__hSOS(AcceptableResponse__uget_logUtil(this), l_tagName, this, jgetf_CONSTRUCTOR(AcceptableResponse__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_acceptableResponseUtil int64 = AcceptableResponseUtil__s_getInstance_0()
	_ = l_acceptableResponseUtil
	if (jexc != 0) {
		return 0
	}
	jm_addAt_2__hIS(jgetf_candidateVector(l_acceptableResponseUtil), l_index, l_candidate)
	if (jexc != 0) {
		return 0
	}
	jm_addAt_2__hIS(jgetf_tagNameVector(l_acceptableResponseUtil), l_index, l_tagName)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AcceptableResponse__new_3(p_candidate int64, p_tagName int64, p_index int64) int64 {
	AcceptableResponse__clinit()
	var this int64 = jnew(jcid_AcceptableResponse, jsize_AcceptableResponse)
	_ = this
	AcceptableResponse__init_3(this, p_candidate, p_tagName, p_index)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

