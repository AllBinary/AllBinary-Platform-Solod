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
// jpackage org.allbinary.logic.communication.log.config.type
// jclass LogConfigTypes extends Object
var LogConfigTypes__sinit int64 = 0
var LogConfigTypes__sv_JSP_ERROR_NO_FUNCTION int64 = 0
func LogConfigTypes__sget_JSP_ERROR_NO_FUNCTION() int64 {
	LogConfigTypes__clinit()
	return LogConfigTypes__sv_JSP_ERROR_NO_FUNCTION
	return 0
}
func LogConfigTypes__sset_JSP_ERROR_NO_FUNCTION(v int64) int64 {
	LogConfigTypes__clinit()
	LogConfigTypes__sv_JSP_ERROR_NO_FUNCTION = v
	return v
	return 0
}
var LogConfigTypes__sv_LOGGING int64 = 0
func LogConfigTypes__sget_LOGGING() int64 {
	LogConfigTypes__clinit()
	return LogConfigTypes__sv_LOGGING
	return 0
}
func LogConfigTypes__sset_LOGGING(v int64) int64 {
	LogConfigTypes__clinit()
	LogConfigTypes__sv_LOGGING = v
	return v
	return 0
}
func LogConfigTypes__clinit() int64 {
	if (LogConfigTypes__sinit != 0) {
		return 0
	}
	LogConfigTypes__sinit = 1
	Object__clinit()
	LogConfigTypes__sv_JSP_ERROR_NO_FUNCTION = jr_literal(&jls_f97ee84294cc, "in JSP Not In Function")
	LogConfigTypes__sv_LOGGING = BasicArrayListD__new_0()
	LogConfigTypes__s_init_0()
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogConfigTypes__initFields(this int64) int64 {
	return 0
	return 0
}
func LogConfigTypes__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogConfigTypes__initFields(this)
	return 0
	return 0
}
func LogConfigTypes__new_0() int64 {
	LogConfigTypes__clinit()
	var this int64 = jnew(jcid_LogConfigTypes, jsize_LogConfigTypes)
	_ = this
	LogConfigTypes__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogConfigTypes__s_init_0() int64 {
	LogConfigTypes__clinit()
	for {
		PreLogUtil__s_put_3__hSSS(jr_literal(&jls_cb84d32b51c3, "Initialize LogconfigTypes"), jr_literal(&jls_bcfa1be00d6f, "LogConfigTypes"), jr_literal(&jls_9fb716096a11, "init()"))
		if (jexc != 0) {
			break
		}
		LogConfigTypeFactory__s_getInstance_0()
		if (jexc != 0) {
			break
		}
		var l_loggingInitInfo int64 = LoggingInitInfo__new_0()
		_ = l_loggingInitInfo
		if (jexc != 0) {
			break
		}
		var l_logConfigTypeVector int64 = jm_getTypeList_0(l_loggingInitInfo)
		_ = l_logConfigTypeVector
		if (jexc != 0) {
			break
		}
		PreLogUtil__s_put_3__hSSS(jr_concat(jr_literal(&jls_179d47a95f61, "Number Of Log Configs: "), jr_strOfLong(jm_getNumberOfLogConfigs_0(l_loggingInitInfo))), jr_literal(&jls_bcfa1be00d6f, "LogConfigTypes"), jr_literal(&jls_9fb716096a11, "init()"))
		if (jexc != 0) {
			break
		}
		PreLogUtil__s_put_3__hSSS(jr_concat(jr_literal(&jls_e7308ca82e9d, "Number Of Log Config Type Names: "), jr_strOfLong(jm_size_0(l_logConfigTypeVector))), jr_literal(&jls_bcfa1be00d6f, "LogConfigTypes"), jr_literal(&jls_9fb716096a11, "init()"))
		if (jexc != 0) {
			break
		}
		jm_addAllList_1__hO(LogConfigTypes__sget_LOGGING(), l_logConfigTypeVector)
		if (jexc != 0) {
			break
		}
		jm_add_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_NETBEANS_MODULE(LogConfigTypeFactory__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		PreLogUtil__s_putSE_4__hSSSU(jr_literal(&jls_ef680c6eb070, "Unable to initialize LogConfigTypes"), jr_literal(&jls_bcfa1be00d6f, "LogConfigTypes"), jr_literal(&jls_9fb716096a11, "init()"), l_e)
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
func LogConfigTypes__s_getInstance_1__pO(p_node int64) int64 {
	LogConfigTypes__clinit()
	var l_node int64 = p_node
	_ = l_node
	var l_nameValueNode int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_NAME(LogConfigTypeData__s_getInstance_0()), jm_getChildNodes_0(l_node))
	_ = l_nameValueNode
	if (jexc != 0) {
		return 0
	}
	var l_name int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_nameValueNode)
	_ = l_name
	if (jexc != 0) {
		return 0
	}
	var l_descriptionValueNode int64 = DomSearchHelper__s_getNodeNoThrow_2__hSU(jgetf_DESCRIPTION(LogConfigTypeData__s_getInstance_0()), jm_getChildNodes_0(l_node))
	_ = l_descriptionValueNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_descriptionValueNode != 0))) {
		var l_description int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_descriptionValueNode)
		_ = l_description
		if (jexc != 0) {
			return 0
		}
	}
	var l_availableLogConfigTypes int64 = LogConfigType__sget_availableLogConfigTypes()
	_ = l_availableLogConfigTypes
	var l_size int64 = jm_size_0(l_availableLogConfigTypes)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_logConfigType int64 = 0
	_ = l_logConfigType
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69269 bool = true
		_ = jfirst_N69269
		for {
			if (!jfirst_N69269) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69269 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_logConfigType = jm_get_1__hI(l_availableLogConfigTypes, l_index)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getName_0(l_logConfigType), l_name) == 0))) {
				return l_logConfigType
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jthrow(Exception__new_1(jr_concat(jr_literal(&jls_c65b86b27e5c, "No Such LogConfigType: "), l_name)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f97ee84294cc int64 = 0
var jls_cb84d32b51c3 int64 = 0
var jls_bcfa1be00d6f int64 = 0
var jls_9fb716096a11 int64 = 0
var jls_179d47a95f61 int64 = 0
var jls_e7308ca82e9d int64 = 0
var jls_ef680c6eb070 int64 = 0
var jls_c65b86b27e5c int64 = 0

