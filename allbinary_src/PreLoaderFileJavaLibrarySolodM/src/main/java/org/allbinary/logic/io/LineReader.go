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
// jclass LineReader extends Object
// jfield LineReader logUtil commonStrings fileName string index idFile idData
var LineReader__sinit int64 = 0
func LineReader__clinit() int64 {
	if (LineReader__sinit != 0) {
		return 0
	}
	LineReader__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func LineReader__initFields(this int64) int64 {
	LineReader__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	LineReader__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	LineReader__uset_index(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LineReader__init_1(this int64, p_fileName int64) int64 {
	var l_fileName int64 = p_fileName
	_ = l_fileName
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LineReader__initFields(this)
	for {
		var l_bytes int64 = jr_newArray(100000)
		_ = l_bytes
		if (jexc != 0) {
			break
		}
		LineReader__uset_fileName(this, l_fileName)
		LineReader__uset_idFile(this, AbFileInputStream__new_1(l_fileName))
		if (jexc != 0) {
			break
		}
		jm_read_1__hA(LineReader__uget_idFile(this), l_bytes)
		if (jexc != 0) {
			break
		}
		LineReader__uset_string(this, jr_newString1(l_bytes))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(LineReader__uget_logUtil(this), jr_concat(jr_literal(&jls_76a51e7b722f, "File: "), l_fileName), this, jr_literal(&jls_d272498b8dc9, "LineReader"), l_e)
		if (jexc != 0) {
			return 0
		}
		{
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LineReader__new_1(p_fileName int64) int64 {
	LineReader__clinit()
	var this int64 = jnew(jcid_LineReader, jsize_LineReader)
	_ = this
	LineReader__init_1(this, p_fileName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LineReader__m_hasNext_0(this int64) int64 {
	for {
		var l_nextIndex int64 = jm_indexOf_2__hSI(LineReader__uget_string(this), jgetf_NEW_LINE(CommonSeps__s_getInstance_0()), LineReader__uget_index(this))
		_ = l_nextIndex
		if (jexc != 0) {
			break
		}
		if jt(jb((l_nextIndex == ((-1))))) {
			return 0
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(LineReader__uget_logUtil(this), jgetf_EXCEPTION(LineReader__uget_commonStrings(this)), this, jr_literal(&jls_baba7e466376, "hasNext"), l_e)
		if (jexc != 0) {
			return 0
		}
		{
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LineReader__m_next_0(this int64) int64 {
	for {
		var l_nextIndex int64 = jm_indexOf_2__hSI(LineReader__uget_string(this), jgetf_NEW_LINE(CommonSeps__s_getInstance_0()), LineReader__uget_index(this))
		_ = l_nextIndex
		if (jexc != 0) {
			break
		}
		if jt(jb((l_nextIndex == ((-1))))) {
			jthrow(Exception__new_1(jr_literal(&jls_a2fb1324533d, "next() should have been called first")))
			if (jexc != 0) {
				break
			}
		}
		var l_temp int64 = jm_substring_2__hII(LineReader__uget_string(this), LineReader__uget_index(this), l_nextIndex)
		_ = l_temp
		if (jexc != 0) {
			break
		}
		LineReader__uset_index(this, ji((l_nextIndex + 1)))
		return l_temp
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(LineReader__uget_logUtil(this), jgetf_EXCEPTION(LineReader__uget_commonStrings(this)), this, jr_literal(&jls_efd76cfc5780, "next"), l_e)
		if (jexc != 0) {
			return 0
		}
		{
		}
		jthrow(l_e)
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
var jls_76a51e7b722f int64 = 0
var jls_d272498b8dc9 int64 = 0
var jls_baba7e466376 int64 = 0
var jls_a2fb1324533d int64 = 0
var jls_efd76cfc5780 int64 = 0

