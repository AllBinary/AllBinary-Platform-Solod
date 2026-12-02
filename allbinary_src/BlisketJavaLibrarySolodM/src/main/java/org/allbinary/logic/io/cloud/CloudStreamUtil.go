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
// jclass CloudStreamUtil extends Object
// jfield CloudStreamUtil logUtil
var CloudStreamUtil__sinit int64 = 0
var CloudStreamUtil__sv_instance int64 = 0
func CloudStreamUtil__sget_instance() int64 {
	CloudStreamUtil__clinit()
	return CloudStreamUtil__sv_instance
	return 0
}
func CloudStreamUtil__sset_instance(v int64) int64 {
	CloudStreamUtil__clinit()
	CloudStreamUtil__sv_instance = v
	return v
	return 0
}
func CloudStreamUtil__clinit() int64 {
	if (CloudStreamUtil__sinit != 0) {
		return 0
	}
	CloudStreamUtil__sinit = 1
	Object__clinit()
	CloudStreamUtil__sv_instance = CloudStreamUtil__new_0()
	return 0
	return 0
}
func CloudStreamUtil__initFields(this int64) int64 {
	CloudStreamUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CloudStreamUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return CloudStreamUtil__initFields(this)
	return 0
}
func CloudStreamUtil__new_0() int64 {
	CloudStreamUtil__clinit()
	var this int64 = jnew(jcid_CloudStreamUtil, jsize_CloudStreamUtil)
	_ = this
	CloudStreamUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CloudStreamUtil__s_getInstance_0() int64 {
	CloudStreamUtil__clinit()
	return CloudStreamUtil__sget_instance()
	return 0
	return 0
}
func CloudStreamUtil__m_getFile_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_inputStream int64 = AbFileInputStream__s_createFromAbFile_1__hO(l_file)
	_ = l_inputStream
	if (jexc != 0) {
		return 0
	}
	var l_available int64 = jm_available_0(l_inputStream)
	_ = l_available
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_available > 0))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CloudStreamUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_e96229eb1314, "Cloud File Bytes: "), jr_strOfLong(l_available)), this, jr_literal(&jls_a3e7426fc484, "processRequest()"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return l_inputStream
	return 0
	return 0
}
func CloudStreamUtil__m_getFileAnyWhere_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_inputStream int64 = AbFileLocalInputStream__new_1(l_file)
	_ = l_inputStream
	if (jexc != 0) {
		return 0
	}
	var l_available int64 = jm_available_0(l_inputStream)
	_ = l_available
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_available > 0))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CloudStreamUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_fb41108d090f, "Local File Bytes: "), jr_strOfLong(l_available)), this, jr_literal(&jls_a3e7426fc484, "processRequest()"))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		l_inputStream = AbFileInputStream__s_createFromAbFile_1__hO(l_file)
		if (jexc != 0) {
			return 0
		}
		l_available = jm_available_0(l_inputStream)
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_available > 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(CloudStreamUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_e96229eb1314, "Cloud File Bytes: "), jr_strOfLong(l_available)), this, jr_literal(&jls_a3e7426fc484, "processRequest()"))
				if (jexc != 0) {
					return 0
				}
			}
		}
	}
	return l_inputStream
	return 0
	return 0
}
func CloudStreamUtil__m_getFileLocal_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_inputStream int64 = AbFileLocalInputStream__new_1(l_file)
	_ = l_inputStream
	if (jexc != 0) {
		return 0
	}
	var l_available int64 = jm_available_0(l_inputStream)
	_ = l_available
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_available > 0))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CloudStreamUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_fb41108d090f, "Local File Bytes: "), jr_strOfLong(l_available)), this, jr_literal(&jls_a3e7426fc484, "processRequest()"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return l_inputStream
	return 0
	return 0
}
var jls_e96229eb1314 int64 = 0
var jls_a3e7426fc484 int64 = 0
var jls_fb41108d090f int64 = 0

