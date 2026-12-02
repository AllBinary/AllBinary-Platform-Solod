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
// jpackage org.allbinary.logic.system.security
// jclass AbKeys extends Object
// jfield AbKeys logUtil
var AbKeys__sinit int64 = 0
var AbKeys__sv_instance int64 = 0
func AbKeys__sget_instance() int64 {
	AbKeys__clinit()
	return AbKeys__sv_instance
	return 0
}
func AbKeys__sset_instance(v int64) int64 {
	AbKeys__clinit()
	AbKeys__sv_instance = v
	return v
	return 0
}
func AbKeys__clinit() int64 {
	if (AbKeys__sinit != 0) {
		return 0
	}
	AbKeys__sinit = 1
	Object__clinit()
	AbKeys__sv_instance = AbKeys__new_0()
	return 0
	return 0
}
func AbKeys__initFields(this int64) int64 {
	AbKeys__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbKeys__s_getInstance_0() int64 {
	AbKeys__clinit()
	return AbKeys__sget_instance()
	return 0
	return 0
}
func AbKeys__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbKeys__initFields(this)
	return 0
	return 0
}
func AbKeys__new_0() int64 {
	AbKeys__clinit()
	var this int64 = jnew(jcid_AbKeys, jsize_AbKeys)
	_ = this
	AbKeys__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbKeys__m_getKey_2__pOS(this int64, p_abeClientInformation int64, p_keyName int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_keyName int64 = p_keyName
	_ = l_keyName
	for {
		jm_putF_3__hSOS(AbKeys__uget_logUtil(this), jr_concat(jr_literal(&jls_e257fe9907b2, "Getting Key: "), l_keyName), this, jr_literal(&jls_98401dc8bde2, "getKey"))
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((jt(jb((jt(jb((jm_compareTo_1__hS(l_keyName, jr_literal(&jls_72cd9716e5df, "DirectX 8")) == 0))) || jt(jb((jm_compareTo_1__hS(l_keyName, jr_literal(&jls_446e3a36d373, "DirectX")) == 0)))))) || jt(jb((jm_compareTo_1__hS(l_keyName, jr_literal(&jls_bc466956e02e, "Low Level")) == 0)))))) || jt(jb((jm_compareTo_1__hS(l_keyName, jr_literal(&jls_4b0c9a91453a, "System Drivers")) == 0)))))) {
			return jr_literal(&jls_116a4312b165, "Temp For Input Library")
		}
		return jm_getKey_1__hS(jm_getLicenseInstance_1__hO(AbeLicenseInterfaceFactory__s_getInstance_0(), l_abeClientInformation), l_keyName)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AbKeys__uget_logUtil(this), jr_literal(&jls_139042fd99ab, "Licensing Failure"), this, jr_literal(&jls_e8ebb6c4d6e0, "getKey()"), l_e)
		if (jexc != 0) {
			return 0
		}
		jthrow(LicensingException__new_1(jr_literal(&jls_1a970d69607f, "Unknown License Failure")))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_e257fe9907b2 int64 = 0
var jls_98401dc8bde2 int64 = 0
var jls_72cd9716e5df int64 = 0
var jls_446e3a36d373 int64 = 0
var jls_bc466956e02e int64 = 0
var jls_4b0c9a91453a int64 = 0
var jls_116a4312b165 int64 = 0
var jls_139042fd99ab int64 = 0
var jls_e8ebb6c4d6e0 int64 = 0
var jls_1a970d69607f int64 = 0

