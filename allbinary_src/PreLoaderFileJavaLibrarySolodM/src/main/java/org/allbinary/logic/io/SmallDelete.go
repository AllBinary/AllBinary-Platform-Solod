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
// jpackage org.allbinary.logic.io
// jclass SmallDelete extends Object
// jfield SmallDelete logUtil commonStrings fileName string
var SmallDelete__sinit int64 = 0
func SmallDelete__clinit() int64 {
	if (SmallDelete__sinit != 0) {
		return 0
	}
	SmallDelete__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func SmallDelete__initFields(this int64) int64 {
	SmallDelete__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	SmallDelete__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SmallDelete__init_1(this int64, p_fileName int64) int64 {
	var l_fileName int64 = p_fileName
	_ = l_fileName
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	SmallDelete__initFields(this)
	SmallDelete__uset_fileName(this, l_fileName)
	SmallDelete__uset_string(this, jm_readAsString_1__hS(AbFileSystem__s_getInstance_0(), l_fileName))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SmallDelete__new_1(p_fileName int64) int64 {
	SmallDelete__clinit()
	var this int64 = jnew(jcid_SmallDelete, jsize_SmallDelete)
	_ = this
	SmallDelete__init_1(this, p_fileName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SmallDelete__m_deleteAtStart_2__pSS(this int64, p_start int64, p_end int64) int64 {
	var l_start int64 = p_start
	_ = l_start
	var l_end int64 = p_end
	_ = l_end
	for {
		var l_beginIndex int64 = 0
		_ = l_beginIndex
		var l_endIndex int64 = 0
		_ = l_endIndex
		l_beginIndex = jm_indexOf_1__hS(SmallDelete__uget_string(this), l_start)
		if (jexc != 0) {
			break
		}
		l_endIndex = jm_indexOf_1__hS(SmallDelete__uget_string(this), l_end)
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((jt(jb((jt(jb((jt(jb((l_endIndex > l_beginIndex))) && jt(jb((l_beginIndex >= 0)))))) && jt(jb((l_endIndex >= 0)))))) && jt(jb((l_beginIndex < 10)))))) && jt(jb((l_endIndex < 525)))))) {
			var l_text int64 = jm_substring_2__hII(SmallDelete__uget_string(this), l_endIndex, jm_length_0(SmallDelete__uget_string(this)))
			_ = l_text
			if (jexc != 0) {
				break
			}
			var l_idFile int64 = FileOutputStream__new_1(SmallDelete__uget_fileName(this))
			_ = l_idFile
			if (jexc != 0) {
				break
			}
			var l_idOutData int64 = DataOutputStream__new_1(l_idFile)
			_ = l_idOutData
			if (jexc != 0) {
				break
			}
			jm_writeBytes_1__hS(l_idOutData, l_text)
			if (jexc != 0) {
				break
			}
			return 1
		}
		return 0
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_IDLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(SmallDelete__uget_logUtil(this), jgetf_EXCEPTION(SmallDelete__uget_commonStrings(this)), this, jr_literal(&jls_36ba04dd5089, "deleteAtStart"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SmallDelete__m_deleteBetween_3__pSSS(this int64, p_start int64, p_end int64, p_newText int64) int64 {
	var l_start int64 = p_start
	_ = l_start
	var l_end int64 = p_end
	_ = l_end
	var l_newText int64 = p_newText
	_ = l_newText
	for {
		var l_beginIndex int64 = 0
		_ = l_beginIndex
		var l_endIndex int64 = 0
		_ = l_endIndex
		l_beginIndex = jm_indexOf_1__hS(SmallDelete__uget_string(this), l_start)
		if (jexc != 0) {
			break
		}
		l_endIndex = jm_indexOf_1__hS(SmallDelete__uget_string(this), l_end)
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((jt(jb((jt(jb((jt(jb((l_endIndex > l_beginIndex))) && jt(jb((l_beginIndex >= 0)))))) && jt(jb((l_endIndex >= 0)))))) && jt(jb((l_beginIndex < 50)))))) && jt(jb((l_endIndex < 425)))))) {
			var l_newStart int64 = jm_substring_2__hII(SmallDelete__uget_string(this), 0, l_beginIndex)
			_ = l_newStart
			if (jexc != 0) {
				break
			}
			var l_text int64 = jm_substring_2__hII(SmallDelete__uget_string(this), ji((l_endIndex + jm_length_0(l_end))), jm_length_0(SmallDelete__uget_string(this)))
			_ = l_text
			if (jexc != 0) {
				break
			}
			var l_idFile int64 = FileOutputStream__new_1(SmallDelete__uget_fileName(this))
			_ = l_idFile
			if (jexc != 0) {
				break
			}
			var l_idOutData int64 = DataOutputStream__new_1(l_idFile)
			_ = l_idOutData
			if (jexc != 0) {
				break
			}
			jm_writeBytes_1__hS(l_idOutData, jr_concat(jr_concat(l_newStart, l_newText), l_text))
			if (jexc != 0) {
				break
			}
			return 1
		}
		return 0
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_IDLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(SmallDelete__uget_logUtil(this), jgetf_EXCEPTION(SmallDelete__uget_commonStrings(this)), this, jr_literal(&jls_36ba04dd5089, "deleteAtStart"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_36ba04dd5089 int64 = 0

