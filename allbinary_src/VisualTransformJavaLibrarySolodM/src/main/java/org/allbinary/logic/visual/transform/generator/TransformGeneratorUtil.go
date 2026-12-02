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
// jpackage org.allbinary.logic.visual.transform.generator
// jclass TransformGeneratorUtil extends Object
// jfield TransformGeneratorUtil logUtil
var TransformGeneratorUtil__sinit int64 = 0
var TransformGeneratorUtil__sv_instance int64 = 0
func TransformGeneratorUtil__sget_instance() int64 {
	TransformGeneratorUtil__clinit()
	return TransformGeneratorUtil__sv_instance
	return 0
}
func TransformGeneratorUtil__sset_instance(v int64) int64 {
	TransformGeneratorUtil__clinit()
	TransformGeneratorUtil__sv_instance = v
	return v
	return 0
}
func TransformGeneratorUtil__clinit() int64 {
	if (TransformGeneratorUtil__sinit != 0) {
		return 0
	}
	TransformGeneratorUtil__sinit = 1
	Object__clinit()
	TransformGeneratorUtil__sv_instance = TransformGeneratorUtil__new_0()
	return 0
	return 0
}
func TransformGeneratorUtil__initFields(this int64) int64 {
	TransformGeneratorUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformGeneratorUtil__s_getInstance_0() int64 {
	TransformGeneratorUtil__clinit()
	return TransformGeneratorUtil__sget_instance()
	return 0
	return 0
}
func TransformGeneratorUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformGeneratorUtil__initFields(this)
	return 0
	return 0
}
func TransformGeneratorUtil__new_0() int64 {
	TransformGeneratorUtil__clinit()
	var this int64 = jnew(jcid_TransformGeneratorUtil, jsize_TransformGeneratorUtil)
	_ = this
	TransformGeneratorUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformGeneratorUtil__m_generate_3__pOOO(this int64, p_abeClientInformation int64, p_transformInfoInterface int64, p_ownerTransformInfoInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_ownerTransformInfoInterface int64 = p_ownerTransformInfoInterface
	_ = l_ownerTransformInfoInterface
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformGeneratorUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_4bf0875358e7, "Generating View: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_b5436f0eafb3, "generate()"))
			if (jexc != 0) {
				break
			}
		}
		var l_componentInterface int64 = jm_getInstance_3__hOSO(TransformFactory__s_getInstance_0(), l_abeClientInformation, jm_getName_0(l_transformInfoInterface), l_ownerTransformInfoInterface)
		_ = l_componentInterface
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_view_0(l_componentInterface)
		_ = l_result
		if (jexc != 0) {
			break
		}
		var l_httpTransformInfoInterface int64 = jm_getTransformInfoInterface_0(l_componentInterface)
		_ = l_httpTransformInfoInterface
		if (jexc != 0) {
			break
		}
		var l_inputOutputTypeData int64 = InputOutputTypeData__s_getInstance_0()
		_ = l_inputOutputTypeData
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_indexOf_1__hS(l_result, jr_literal(&jls_e81cb3a05364, "<HTML>")) >= 0))) {
			jm_put_2__hSS(jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jgetf_NAME(l_inputOutputTypeData), jgetf_DEFAULT(l_inputOutputTypeData))
			if (jexc != 0) {
				break
			}
		} else {
			jm_put_2__hSS(jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jgetf_NAME(l_inputOutputTypeData), jgetf_DEFAULT_FRAGMENT(l_inputOutputTypeData))
			if (jexc != 0) {
				break
			}
		}
		jm_process_1__hS(StoreFileGenerator__new_1(jm_getTransformInfoInterface_0(l_componentInterface)), l_result)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformGeneratorUtil__uget_logUtil(this), jr_literal(&jls_e606a086ea31, "Failed to generate a view"), this, jr_literal(&jls_b5436f0eafb3, "generate()"), l_e)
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
func TransformGeneratorUtil__m_generate_3__pOOO(this int64, p_abeClientInformation int64, p_transformInfoDomNode int64, p_ownerTransformInfoInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoDomNode int64 = p_transformInfoDomNode
	_ = l_transformInfoDomNode
	var l_ownerTransformInfoInterface int64 = p_ownerTransformInfoInterface
	_ = l_ownerTransformInfoInterface
	jm_generate_3__hOUO(this, l_abeClientInformation, jm_getTransformInfoInterface_0(l_transformInfoDomNode), l_ownerTransformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_4bf0875358e7 int64 = 0
var jls_b5436f0eafb3 int64 = 0
var jls_e81cb3a05364 int64 = 0
var jls_e606a086ea31 int64 = 0

