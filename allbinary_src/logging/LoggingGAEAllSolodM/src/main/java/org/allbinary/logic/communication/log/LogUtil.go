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
// jpackage org.allbinary.logic.communication.log
// jclass LogUtil extends Object
// jfield LogUtil logger logFormatUtil
var LogUtil__sinit int64 = 0
var LogUtil__sv_instance int64 = 0
func LogUtil__sget_instance() int64 {
	LogUtil__clinit()
	return LogUtil__sv_instance
	return 0
}
func LogUtil__sset_instance(v int64) int64 {
	LogUtil__clinit()
	LogUtil__sv_instance = v
	return v
	return 0
}
func LogUtil__clinit() int64 {
	if (LogUtil__sinit != 0) {
		return 0
	}
	LogUtil__sinit = 1
	Object__clinit()
	LogUtil__sv_instance = LogUtil__new_0()
	return 0
	return 0
}
func LogUtil__initFields(this int64) int64 {
	LogUtil__uset_logger(this, Logger__s_getLogger_1__hS(jm_getName_0(jr_literal(&jls_bf72d9b1138f, "LogUtil"))))
	if (jexc != 0) {
		return 0
	}
	LogUtil__uset_logFormatUtil(this, LogFormatUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogUtil__s_getInstance_0() int64 {
	LogUtil__clinit()
	return LogUtil__sget_instance()
	return 0
	return 0
}
func LogUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogUtil__initFields(this)
	return 0
	return 0
}
func LogUtil__new_0() int64 {
	LogUtil__clinit()
	var this int64 = jnew(jcid_LogUtil, jsize_LogUtil)
	_ = this
	LogUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogUtil__m_putL_1__pO(this int64, p_log int64) int64 {
	var l_log int64 = p_log
	_ = l_log
	var l_specialMessage int64 = jm_getSpecialMessage_0(l_log)
	_ = l_specialMessage
	if (jexc != 0) {
		return 0
	}
	var l_anyType int64 = jm_getObject_0(l_log)
	_ = l_anyType
	if (jexc != 0) {
		return 0
	}
	var l_functionName int64 = jm_getFunctionName_0(l_log)
	_ = l_functionName
	if (jexc != 0) {
		return 0
	}
	var l_exception int64 = jm_getThrowable_0(l_log)
	_ = l_exception
	if (jexc != 0) {
		return 0
	}
	jm_put_4__hSOSO(this, l_specialMessage, l_anyType, l_functionName, l_exception)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogUtil__m_putF_3__pSOS(this int64, p_specialMessage int64, p_anyType int64, p_functionName int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	jm_put_4__hSOSU(this, l_specialMessage, l_anyType, l_functionName, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogUtil__m_putFS_3__pSSS(this int64, p_specialMessage int64, p_className int64, p_functionName int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_className int64 = p_className
	_ = l_className
	var l_functionName int64 = p_functionName
	_ = l_functionName
	jm_putS_4__hSSSU(this, l_specialMessage, l_className, l_functionName, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogUtil__m_put_4__pSOSO(this int64, p_specialMessage int64, p_anyType int64, p_functionName int64, p_exception int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_exception int64 = p_exception
	_ = l_exception
	for {
		var l_className int64 = jgetf_EMPTY(CommonStrings__s_getInstance_0())
		_ = l_className
		if (jexc != 0) {
			break
		}
		var l_clazz int64 = jr_classNameOf(l_anyType)
		_ = l_clazz
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_getName_0(l_clazz) != 0))) {
			l_className = jm_getName_0(l_clazz)
			if (jexc != 0) {
				break
			}
		}
		var l_message int64 = jm_getS_3__hSSS(LogUtil__uget_logFormatUtil(this), l_className, l_functionName, l_specialMessage)
		_ = l_message
		if (jexc != 0) {
			break
		}
		if jt(jb((l_exception != 0))) {
			jm_log_3__hUSO(LogUtil__uget_logger(this), Level__sget_SEVERE(), l_message, l_exception)
			if (jexc != 0) {
				break
			}
		} else {
			jm_log_2__hUS(LogUtil__uget_logger(this), Level__sget_INFO(), l_message)
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogUtil__m_putS_4__pSSSO(this int64, p_specialMessage int64, p_className int64, p_functionName int64, p_exception int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_className int64 = p_className
	_ = l_className
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_exception int64 = p_exception
	_ = l_exception
	for {
		var l_message int64 = jm_getS_3__hSSS(LogUtil__uget_logFormatUtil(this), l_className, l_functionName, l_specialMessage)
		_ = l_message
		if (jexc != 0) {
			break
		}
		if jt(jb((l_exception != 0))) {
			jm_log_3__hUSO(LogUtil__uget_logger(this), Level__sget_SEVERE(), l_message, l_exception)
			if (jexc != 0) {
				break
			}
		} else {
			jm_log_2__hUS(LogUtil__uget_logger(this), Level__sget_INFO(), l_message)
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_bf72d9b1138f int64 = 0

