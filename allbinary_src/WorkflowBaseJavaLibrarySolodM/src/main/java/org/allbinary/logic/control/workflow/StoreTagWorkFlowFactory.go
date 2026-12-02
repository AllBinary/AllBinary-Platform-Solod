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
// jpackage org.allbinary.logic.control.workflow
// jclass StoreTagWorkFlowFactory extends Object
// jfield StoreTagWorkFlowFactory logUtil
var StoreTagWorkFlowFactory__sinit int64 = 0
var StoreTagWorkFlowFactory__sv_instance int64 = 0
func StoreTagWorkFlowFactory__sget_instance() int64 {
	StoreTagWorkFlowFactory__clinit()
	return StoreTagWorkFlowFactory__sv_instance
	return 0
}
func StoreTagWorkFlowFactory__sset_instance(v int64) int64 {
	StoreTagWorkFlowFactory__clinit()
	StoreTagWorkFlowFactory__sv_instance = v
	return v
	return 0
}
func StoreTagWorkFlowFactory__clinit() int64 {
	if (StoreTagWorkFlowFactory__sinit != 0) {
		return 0
	}
	StoreTagWorkFlowFactory__sinit = 1
	Object__clinit()
	StoreTagWorkFlowFactory__sv_instance = StoreTagWorkFlowFactory__new_0()
	return 0
	return 0
}
func StoreTagWorkFlowFactory__initFields(this int64) int64 {
	StoreTagWorkFlowFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreTagWorkFlowFactory__s_getInstance_0() int64 {
	StoreTagWorkFlowFactory__clinit()
	return StoreTagWorkFlowFactory__sget_instance()
	return 0
	return 0
}
func StoreTagWorkFlowFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreTagWorkFlowFactory__initFields(this)
	return 0
	return 0
}
func StoreTagWorkFlowFactory__new_0() int64 {
	StoreTagWorkFlowFactory__clinit()
	var this int64 = jnew(jcid_StoreTagWorkFlowFactory, jsize_StoreTagWorkFlowFactory)
	_ = this
	StoreTagWorkFlowFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreTagWorkFlowFactory__m_getInstance_3__pOOO(this int64, p_abeClientInformation int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	for {
		var l_workFlowClassName int64 = jm_get_1__hS(l_propertiesHashMap, DynamicObjectData__sget_NAME())
		_ = l_workFlowClassName
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3df6fb93db6e, "Creating WorkFlow: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_workFlowClassName)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_53f32b31a1e5, "->"))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_classNameOf(StoreTagWorkFlowFactory__sget_instance()))
			if (jexc != 0) {
				break
			}
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(StoreTagWorkFlowFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_GET_INSTANCE(l_commonStrings))
			if (jexc != 0) {
				break
			}
		}
		var l_params int64 = jr_newArray(2)
		_ = l_params
		if (jexc != 0) {
			break
		}
		var l_classes int64 = jr_newArray(2)
		_ = l_classes
		if (jexc != 0) {
			break
		}
		jr_aset(l_classes, 0, jr_classNameOf(l_propertiesHashMap))
		if (jexc != 0) {
			break
		}
		jr_aset(l_classes, 1, jm_getClass_2__hOS(AbeFactory__s_getInstance_0(), l_abeClientInformation, jr_literal(&jls_0e143ae470cf, "javax.servlet.jsp.PageContext")))
		if (jexc != 0) {
			break
		}
		jr_aset(l_params, 0, l_propertiesHashMap)
		if (jexc != 0) {
			break
		}
		jr_aset(l_params, 1, l_pageContext)
		if (jexc != 0) {
			break
		}
		return jm_getInstance_4__hOSAA(AbeFactory__s_getInstance_0(), l_abeClientInformation, l_workFlowClassName, l_classes, l_params)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_workFlowClassName int64 = jm_get_1__hS(l_propertiesHashMap, DynamicObjectData__sget_NAME())
			_ = l_workFlowClassName
			if (jexc != 0) {
				return 0
			}
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fd394790114c, "Error Creating WorkFlow: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, l_workFlowClassName)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_53f32b31a1e5, "->"))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_classNameOf(StoreTagWorkFlowFactory__sget_instance()))
			if (jexc != 0) {
				return 0
			}
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(StoreTagWorkFlowFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_workFlowClassName int64 = jm_get_1__hS(l_propertiesHashMap, DynamicObjectData__sget_NAME())
			_ = l_workFlowClassName
			if (jexc != 0) {
				return 0
			}
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fd394790114c, "Error Creating WorkFlow: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, l_workFlowClassName)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_53f32b31a1e5, "->"))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_classNameOf(StoreTagWorkFlowFactory__sget_instance()))
			if (jexc != 0) {
				return 0
			}
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(StoreTagWorkFlowFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
			if (jexc != 0) {
				return 0
			}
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
var jls_3df6fb93db6e int64 = 0
var jls_53f32b31a1e5 int64 = 0
var jls_0e143ae470cf int64 = 0
var jls_fd394790114c int64 = 0

