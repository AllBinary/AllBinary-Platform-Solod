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
// jpackage org.allbinary.logic.communication.http.file.upload
// jclass HttpFileUploadUtil extends Object
// jfield HttpFileUploadUtil logUtil
var HttpFileUploadUtil__sinit int64 = 0
var HttpFileUploadUtil__sv_instance int64 = 0
func HttpFileUploadUtil__sget_instance() int64 {
	HttpFileUploadUtil__clinit()
	return HttpFileUploadUtil__sv_instance
	return 0
}
func HttpFileUploadUtil__sset_instance(v int64) int64 {
	HttpFileUploadUtil__clinit()
	HttpFileUploadUtil__sv_instance = v
	return v
	return 0
}
func HttpFileUploadUtil__clinit() int64 {
	if (HttpFileUploadUtil__sinit != 0) {
		return 0
	}
	HttpFileUploadUtil__sinit = 1
	Object__clinit()
	HttpFileUploadUtil__sv_instance = HttpFileUploadUtil__new_0()
	return 0
	return 0
}
func HttpFileUploadUtil__initFields(this int64) int64 {
	HttpFileUploadUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HttpFileUploadUtil__s_getInstance_0() int64 {
	HttpFileUploadUtil__clinit()
	return HttpFileUploadUtil__sget_instance()
	return 0
	return 0
}
func HttpFileUploadUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HttpFileUploadUtil__initFields(this)
	return 0
	return 0
}
func HttpFileUploadUtil__new_0() int64 {
	HttpFileUploadUtil__clinit()
	var this int64 = jnew(jcid_HttpFileUploadUtil, jsize_HttpFileUploadUtil)
	_ = this
	HttpFileUploadUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HttpFileUploadUtil__m_isValid_1__pO(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	if jt(jb((jt(jb((l_anyType != 0))) && jt(jnot((jb(jisa(jclass(l_anyType), jcid_String)))))))) {
		if jt(jb(jisa(jclass(l_anyType), jcid_FileItem))) {
			return 1
		} else {
			jthrow(Exception__new_1(jr_concat(jr_literal(&jls_97cd85a9da27, "Object Not Instance Of FileItem but is: "), ClassUtil__s_viewAll_2__hOS(l_anyType, jgetf_NEW_LINE(CommonSeps__s_getInstance_0())))))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
	return 0
}
func HttpFileUploadUtil__s_log_1__pO(p_fileItem int64) int64 {
	HttpFileUploadUtil__clinit()
	var l_fileItem int64 = p_fileItem
	_ = l_fileItem
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_commonSeps int64 = CommonSeps__s_getInstance_0()
	_ = l_commonSeps
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5d5321a27611, "FileItem Log:"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0b906635e928, "Content Type:"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jm_getContentType_0(l_fileItem))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bdc88eb6bd4f, "Field Name:"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jm_getFieldName_0(l_fileItem))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_104d4be0c479, "Name:"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getName_0(l_fileItem))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_57113947adf4, "Size:"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_555e183f0d2b, " Not Calculated Yet"))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTP(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(l_logUtil, jm_toString_0(l_stringBuffer), HttpFileUploadUtil__s_getInstance_0(), jr_literal(&jls_c486e4253da8, "log()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func HttpFileUploadUtil__s_log_1__pO(p_fileItem int64) int64 {
	HttpFileUploadUtil__clinit()
	var l_fileItem int64 = p_fileItem
	_ = l_fileItem
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_commonSeps int64 = CommonSeps__s_getInstance_0()
	_ = l_commonSeps
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5d5321a27611, "FileItem Log:"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0b906635e928, "Content Type:"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jm_getContentType_0(l_fileItem))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bdc88eb6bd4f, "Field Name:"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jm_getFieldName_0(l_fileItem))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_104d4be0c479, "Name:"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getName_0(l_fileItem))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_57113947adf4, "Size:"))
	if (jexc != 0) {
		return 0
	}
	jm_appendlong_1__hU(l_stringBuffer, jm_getSize_0(l_fileItem))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(l_logUtil, jm_toString_0(l_stringBuffer), HttpFileUploadUtil__s_getInstance_0(), jr_literal(&jls_c486e4253da8, "log()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_97cd85a9da27 int64 = 0
var jls_5d5321a27611 int64 = 0
var jls_0b906635e928 int64 = 0
var jls_bdc88eb6bd4f int64 = 0
var jls_104d4be0c479 int64 = 0
var jls_57113947adf4 int64 = 0
var jls_555e183f0d2b int64 = 0
var jls_c486e4253da8 int64 = 0

