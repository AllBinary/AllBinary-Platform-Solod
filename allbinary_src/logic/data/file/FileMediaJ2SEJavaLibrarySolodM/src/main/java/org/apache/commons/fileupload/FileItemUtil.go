// Generated Code Do Not Modify
// jpackage org.apache.commons.fileupload
// jclass FileItemUtil extends Object
// jfield FileItemUtil logUtil DEFAULT_CHARSET
var FileItemUtil__sinit int64 = 0
var FileItemUtil__sv_instance int64 = 0
func FileItemUtil__sget_instance() int64 {
	FileItemUtil__clinit()
	return FileItemUtil__sv_instance
	return 0
}
func FileItemUtil__sset_instance(v int64) int64 {
	FileItemUtil__clinit()
	FileItemUtil__sv_instance = v
	return v
	return 0
}
func FileItemUtil__clinit() int64 {
	if (FileItemUtil__sinit != 0) {
		return 0
	}
	FileItemUtil__sinit = 1
	Object__clinit()
	FileItemUtil__sv_instance = FileItemUtil__new_0()
	return 0
	return 0
}
func FileItemUtil__initFields(this int64) int64 {
	FileItemUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	FileItemUtil__uset_DEFAULT_CHARSET(this, jr_literal(&jls_f1a828714380, "ISO-8859-1"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileItemUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return FileItemUtil__initFields(this)
	return 0
}
func FileItemUtil__new_0() int64 {
	FileItemUtil__clinit()
	var this int64 = jnew(jcid_FileItemUtil, jsize_FileItemUtil)
	_ = this
	FileItemUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileItemUtil__s_getInstance_0() int64 {
	FileItemUtil__clinit()
	return FileItemUtil__sget_instance()
	return 0
	return 0
}
func FileItemUtil__m_getString_1__pA(this int64, p_byteArray int64) int64 {
	var l_byteArray int64 = p_byteArray
	_ = l_byteArray
	return jr_newString1(l_byteArray)
	return 0
	return 0
}
func FileItemUtil__m_getString_1__pO(this int64, p_fileItem int64) int64 {
	var l_fileItem int64 = p_fileItem
	_ = l_fileItem
	return jr_newString1(jm_getBytes_1__hO(this, l_fileItem))
	return 0
	return 0
}
func FileItemUtil__m_getBytes_1__pO(this int64, p_fileItem int64) int64 {
	var l_fileItem int64 = p_fileItem
	_ = l_fileItem
	var l_streamUtil int64 = StreamUtil__s_getInstance_0()
	_ = l_streamUtil
	if (jexc != 0) {
		return 0
	}
	var l_inputStream int64 = 0
	_ = l_inputStream
	var l_outputStream int64 = 0
	_ = l_outputStream
	for {
		l_inputStream = jm_openStream_0(l_fileItem)
		if (jexc != 0) {
			break
		}
		l_outputStream = ByteArrayOutputStream__new_0()
		if (jexc != 0) {
			break
		}
		if jt(jm_isFormField_0(l_fileItem)) {
			jm_putF_3__hSOS(FileItemUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_faadc7bb7918, "FileItemStream FieldName: "), jr_strOf(jm_getFieldName_0(l_fileItem))), this, jr_literal(&jls_68f420e53deb, "write()"))
			if (jexc != 0) {
				break
			}
		} else {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_852b446248cf, "Uploaded File FieldName: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_getFieldName_0(l_fileItem))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c55db5d5d70c, " name = "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(l_fileItem))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(FileItemUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_68f420e53deb, "write()"))
			if (jexc != 0) {
				break
			}
		}
		l_outputStream = jm_get_3__hOOA(l_streamUtil, l_inputStream, l_outputStream, jr_newArray(16384))
		if (jexc != 0) {
			break
		}
		return jm_toByteArray_0(l_outputStream)
		break
	}
	{
		var jsave_N70239 int64 = jexc
		_ = jsave_N70239
		jexc = 0
		jm_close_1__hO(l_streamUtil, l_outputStream)
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(l_streamUtil, l_inputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N70239
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileItemUtil__m_write_2__pOO(this int64, p_fileItem int64, p_file int64) int64 {
	var l_fileItem int64 = p_fileItem
	_ = l_fileItem
	var l_file int64 = p_file
	_ = l_file
	jm_write_1__hU(l_fileItem, AbFileNativeUtil__s_get_1__hO(l_file))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f1a828714380 int64 = 0
var jls_faadc7bb7918 int64 = 0
var jls_68f420e53deb int64 = 0
var jls_852b446248cf int64 = 0
var jls_c55db5d5d70c int64 = 0

