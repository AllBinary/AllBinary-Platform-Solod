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
// jfield UniqueIdGenerator logUtil newFile id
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
	UniqueIdGenerator__uset_id(this, 0)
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
		jm_createNewFile_0(UniqueIdGenerator__uget_newFile(this))
		if (jexc != 0) {
			break
		}
		var l_idData int64 = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), UniqueIdGenerator__uget_newFile(this))
		_ = l_idData
		if (jexc != 0) {
			break
		}
		jm_writeLong_1__hI(l_idData, l_value)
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
	UniqueIdGenerator__uset_newFile(this, AbFile__s_createAbFile_1__hS(l_filePathName))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UniqueIdGenerator__m_getNext_0(this int64) int64 {
	var l_idData int64 = 0
	_ = l_idData
	var l_idOutData int64 = 0
	_ = l_idOutData
	for {
		var l_idFile int64 = AbFileInputStream__s_createFromAbFile_1__hO(UniqueIdGenerator__uget_newFile(this))
		_ = l_idFile
		if (jexc != 0) {
			break
		}
		l_idData = AbDataInputStream__new_1(l_idFile)
		if (jexc != 0) {
			break
		}
		UniqueIdGenerator__uset_id(this, jm_readLong_0(l_idData))
		if (jexc != 0) {
			break
		}
		var l_idOutFile int64 = AbFileOutputStream__s_createFromAbFile_1__hO(UniqueIdGenerator__uget_newFile(this))
		_ = l_idOutFile
		if (jexc != 0) {
			break
		}
		l_idOutData = AbDataOutputStream__new_1(l_idOutFile)
		if (jexc != 0) {
			break
		}
		jm_writeLong_1__hL(l_idOutData, jladd(UniqueIdGenerator__uget_id(this), 1))
		if (jexc != 0) {
			break
		}
		var l_idLong int64 = Long__new_1(UniqueIdGenerator__uget_id(this))
		_ = l_idLong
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
	{
		var jsave_N73346 int64 = jexc
		_ = jsave_N73346
		jexc = 0
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_idData)
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_idOutData)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N73346
		}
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

