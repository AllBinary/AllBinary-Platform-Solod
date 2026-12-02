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
// jpackage org.allbinary.data.generator
// jclass UniqueIdGenerator extends Object implements IdGeneratorInterface
// jfield UniqueIdGenerator logUtil idGeneratorEntity name
var UniqueIdGenerator__sinit int64 = 0
var UniqueIdGenerator__sv_EXT int64 = 0
func UniqueIdGenerator__sget_EXT() int64 {
	UniqueIdGenerator__clinit()
	return UniqueIdGenerator__sv_EXT
	return 0
}
func UniqueIdGenerator__sset_EXT(v int64) int64 {
	UniqueIdGenerator__clinit()
	UniqueIdGenerator__sv_EXT = v
	return v
	return 0
}
func UniqueIdGenerator__clinit() int64 {
	if (UniqueIdGenerator__sinit != 0) {
		return 0
	}
	UniqueIdGenerator__sinit = 1
	Object__clinit()
	UniqueIdGenerator__sv_EXT = jr_literal(&jls_b162098cc6a1, ".unq")
	return 0
	return 0
}
func UniqueIdGenerator__initFields(this int64) int64 {
	UniqueIdGenerator__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UniqueIdGenerator__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UniqueIdGenerator__initFields(this)
	UniqueIdGenerator__uset_idGeneratorEntity(this, IdGeneratorEntityFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UniqueIdGenerator__new_0() int64 {
	UniqueIdGenerator__clinit()
	var this int64 = jnew(jcid_UniqueIdGenerator, jsize_UniqueIdGenerator)
	_ = this
	UniqueIdGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UniqueIdGenerator__m_initialize_1__pI(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	for {
		var l_vector int64 = BasicArrayListD__new_0()
		_ = l_vector
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, UniqueIdGenerator__uget_name(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_toString_0(Long__s_valueOf_1__hI(l_value)))
		if (jexc != 0) {
			break
		}
		jm_insert_1__hO(UniqueIdGenerator__uget_idGeneratorEntity(this), l_vector)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_IDLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(UniqueIdGenerator__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_3e55a6e96f72, "initialize"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UniqueIdGenerator__m_setFile_2__pSS(this int64, p_filePathName int64, p_name int64) int64 {
	var l_filePathName int64 = p_filePathName
	_ = l_filePathName
	var l_name int64 = p_name
	_ = l_name
	UniqueIdGenerator__uset_name(this, l_name)
	return 0
	return 0
}
func UniqueIdGenerator__m_getNext_0(this int64) int64 {
	for {
		var l_idLong int64 = jm_get_1__hS(UniqueIdGenerator__uget_idGeneratorEntity(this), UniqueIdGenerator__uget_name(this))
		_ = l_idLong
		if (jexc != 0) {
			break
		}
		var l_newValue int64 = Long__s_valueOf_1__hL(jladd(jm_longValue_0(l_idLong), 1))
		_ = l_newValue
		if (jexc != 0) {
			break
		}
		jm_update_2__hSO(UniqueIdGenerator__uget_idGeneratorEntity(this), UniqueIdGenerator__uget_name(this), l_newValue)
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_idLong)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_IDLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(UniqueIdGenerator__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_f09bc360496f, "getNext"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_679348fd6db8, "Error")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_b162098cc6a1 int64 = 0
var jls_3e55a6e96f72 int64 = 0
var jls_f09bc360496f int64 = 0
var jls_679348fd6db8 int64 = 0

