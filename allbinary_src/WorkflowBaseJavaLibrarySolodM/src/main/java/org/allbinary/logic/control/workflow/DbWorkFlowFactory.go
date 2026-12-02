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
// jclass DbWorkFlowFactory extends Object
// jfield DbWorkFlowFactory logUtil
var DbWorkFlowFactory__sinit int64 = 0
var DbWorkFlowFactory__sv_instance int64 = 0
func DbWorkFlowFactory__sget_instance() int64 {
	DbWorkFlowFactory__clinit()
	return DbWorkFlowFactory__sv_instance
	return 0
}
func DbWorkFlowFactory__sset_instance(v int64) int64 {
	DbWorkFlowFactory__clinit()
	DbWorkFlowFactory__sv_instance = v
	return v
	return 0
}
func DbWorkFlowFactory__clinit() int64 {
	if (DbWorkFlowFactory__sinit != 0) {
		return 0
	}
	DbWorkFlowFactory__sinit = 1
	Object__clinit()
	DbWorkFlowFactory__sv_instance = DbWorkFlowFactory__new_0()
	return 0
	return 0
}
func DbWorkFlowFactory__initFields(this int64) int64 {
	DbWorkFlowFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DbWorkFlowFactory__s_getInstance_0() int64 {
	DbWorkFlowFactory__clinit()
	return DbWorkFlowFactory__sget_instance()
	return 0
	return 0
}
func DbWorkFlowFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DbWorkFlowFactory__initFields(this)
	return 0
	return 0
}
func DbWorkFlowFactory__new_0() int64 {
	DbWorkFlowFactory__clinit()
	var this int64 = jnew(jcid_DbWorkFlowFactory, jsize_DbWorkFlowFactory)
	_ = this
	DbWorkFlowFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DbWorkFlowFactory__m_getInstance_2__pOO(this int64, p_abeClientInformation int64, p_hashMap int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	for {
		var l_className int64 = jm_get_1__hS(l_hashMap, DynamicObjectData__sget_NAME())
		_ = l_className
		if (jexc != 0) {
			break
		}
		var l_params int64 = jr_newArray(1)
		_ = l_params
		if (jexc != 0) {
			break
		}
		var l_classes int64 = jr_newArray(1)
		_ = l_classes
		if (jexc != 0) {
			break
		}
		jr_aset(l_classes, 0, jr_classNameOf(l_hashMap))
		if (jexc != 0) {
			break
		}
		jr_aset(l_params, 0, l_hashMap)
		if (jexc != 0) {
			break
		}
		var l_anyType int64 = jm_getInstance_4__hOSAA(AbeFactory__s_getInstance_0(), l_abeClientInformation, l_className, l_classes, l_params)
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		return WorkFlowWrapper__new_1(l_anyType)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(DbWorkFlowFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_faa00345080b, "getInstance(HashMap)"), l_e)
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
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(DbWorkFlowFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_faa00345080b, "getInstance(HashMap)"), l_e)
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
var jls_faa00345080b int64 = 0

