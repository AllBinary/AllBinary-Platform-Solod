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
// jpackage org.allbinary.logic.visual.transform.template
// jclass TransformTemplateFactory extends Object
// jfield TransformTemplateFactory logUtil
var TransformTemplateFactory__sinit int64 = 0
var TransformTemplateFactory__sv_instance int64 = 0
func TransformTemplateFactory__sget_instance() int64 {
	TransformTemplateFactory__clinit()
	return TransformTemplateFactory__sv_instance
	return 0
}
func TransformTemplateFactory__sset_instance(v int64) int64 {
	TransformTemplateFactory__clinit()
	TransformTemplateFactory__sv_instance = v
	return v
	return 0
}
func TransformTemplateFactory__clinit() int64 {
	if (TransformTemplateFactory__sinit != 0) {
		return 0
	}
	TransformTemplateFactory__sinit = 1
	Object__clinit()
	TransformTemplateFactory__sv_instance = TransformTemplateFactory__new_0()
	return 0
	return 0
}
func TransformTemplateFactory__initFields(this int64) int64 {
	TransformTemplateFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformTemplateFactory__s_getInstance_0() int64 {
	TransformTemplateFactory__clinit()
	return TransformTemplateFactory__sget_instance()
	return 0
	return 0
}
func TransformTemplateFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformTemplateFactory__initFields(this)
	return 0
	return 0
}
func TransformTemplateFactory__new_0() int64 {
	TransformTemplateFactory__clinit()
	var this int64 = jnew(jcid_TransformTemplateFactory, jsize_TransformTemplateFactory)
	_ = this
	TransformTemplateFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformTemplateFactory__m_getInstance_4__pOSOO(this int64, p_abeClientInformation int64, p_templateName int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_templateName int64 = p_templateName
	_ = l_templateName
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	for {
		var l_transformInfoEntity int64 = TransformInfoEntityBuilder__s_getInstance_0()
		_ = l_transformInfoEntity
		if (jexc != 0) {
			break
		}
		var l_transformInfoInterface int64 = jm_get_3__hSOO(l_transformInfoEntity, l_templateName, l_propertiesHashMap, l_pageContext)
		_ = l_transformInfoInterface
		if (jexc != 0) {
			break
		}
		return jm_getInstance_2__hOO(TransformInfoObjectFactory__s_getInstance_0(), l_abeClientInformation, l_transformInfoInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_cb901d85d10e, "Failed To Get Instance")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformTemplateFactory__uget_logUtil(this), jr_concat(jr_concat(l_error, l_templateName), jr_literal(&jls_b90d6a664ee2, "->TemplateFactory")), this, jr_literal(&jls_60edae26daf6, "getInstance(viewName, HashMap, PageContext)"), l_e)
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
var jls_cb901d85d10e int64 = 0
var jls_b90d6a664ee2 int64 = 0
var jls_60edae26daf6 int64 = 0

