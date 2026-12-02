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
// jpackage org.allbinary.logic.visual.transform
// jclass TransformFactory extends Object
// jfield TransformFactory logUtil commonStrings
var TransformFactory__sinit int64 = 0
var TransformFactory__sv_instance int64 = 0
func TransformFactory__sget_instance() int64 {
	TransformFactory__clinit()
	return TransformFactory__sv_instance
	return 0
}
func TransformFactory__sset_instance(v int64) int64 {
	TransformFactory__clinit()
	TransformFactory__sv_instance = v
	return v
	return 0
}
func TransformFactory__clinit() int64 {
	if (TransformFactory__sinit != 0) {
		return 0
	}
	TransformFactory__sinit = 1
	Object__clinit()
	TransformFactory__sv_instance = TransformFactory__new_0()
	return 0
	return 0
}
func TransformFactory__initFields(this int64) int64 {
	TransformFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TransformFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformFactory__s_getInstance_0() int64 {
	TransformFactory__clinit()
	return TransformFactory__sget_instance()
	return 0
	return 0
}
func TransformFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformFactory__initFields(this)
	return 0
	return 0
}
func TransformFactory__new_0() int64 {
	TransformFactory__clinit()
	var this int64 = jnew(jcid_TransformFactory, jsize_TransformFactory)
	_ = this
	TransformFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformFactory__m_getInstance_3__pOSO(this int64, p_abeClientInformation int64, p_viewName int64, p_ownerTransformInfoInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_viewName int64 = p_viewName
	_ = l_viewName
	var l_ownerTransformInfoInterface int64 = p_ownerTransformInfoInterface
	_ = l_ownerTransformInfoInterface
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_90d918223764, "Creating Transform: "), l_viewName), this, jgetf_GET_INSTANCE(TransformFactory__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		var l_ownerTransformInfoHttpInterface int64 = l_ownerTransformInfoInterface
		_ = l_ownerTransformInfoHttpInterface
		var l_transformInfoEntity int64 = TransformInfoEntityBuilder__s_getInstance_0()
		_ = l_transformInfoEntity
		if (jexc != 0) {
			break
		}
		var l_transformInfoInterface int64 = jm_get_3__hSUU(l_transformInfoEntity, l_viewName, jm_getPropertiesHashMap_0(l_ownerTransformInfoHttpInterface), jm_getPageContext_0(l_ownerTransformInfoHttpInterface))
		_ = l_transformInfoInterface
		if (jexc != 0) {
			break
		}
		if jt(jb((l_transformInfoInterface == 0))) {
			jthrow(Exception__new_1(jr_concat(jr_literal(&jls_ebf64d31ed7d, "No Such View In DB: "), l_viewName)))
			if (jexc != 0) {
				break
			}
		}
		jm_setChild_0(l_transformInfoInterface)
		if (jexc != 0) {
			break
		}
		var l_anyType int64 = jm_getInstance_2__hOO(TransformInfoObjectFactory__s_getInstance_0(), l_abeClientInformation, l_transformInfoInterface)
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_e4ba31bffc5c, "Created Transform: "), l_viewName), this, jgetf_GET_INSTANCE(TransformFactory__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_anyType
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformFactory__uget_logUtil(this), jgetf_EXCEPTION(TransformFactory__uget_commonStrings(this)), this, jgetf_GET_INSTANCE(TransformFactory__uget_commonStrings(this)), l_e)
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
func TransformFactory__m_getInstance_3__pOOO(this int64, p_abeClientInformation int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	for {
		var l_transformInfoData int64 = TransformInfoData__s_getInstance_0()
		_ = l_transformInfoData
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_90d918223764, "Creating Transform: "), jr_strOf(jm_get_1__hS(l_propertiesHashMap, jgetf_NAME(l_transformInfoData)))), this, jgetf_GET_INSTANCE(TransformFactory__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		var l_transformInfoEntity int64 = TransformInfoEntityBuilder__s_getInstance_0()
		_ = l_transformInfoEntity
		if (jexc != 0) {
			break
		}
		var l_transformInfoInterface int64 = jm_get_3__hOOO(l_transformInfoEntity, jm_get_1__hS(l_propertiesHashMap, jgetf_NAME(l_transformInfoData)), l_propertiesHashMap, l_pageContext)
		_ = l_transformInfoInterface
		if (jexc != 0) {
			break
		}
		if jt(jb((l_transformInfoInterface != 0))) {
			jm_override_1__hO(l_transformInfoInterface, l_propertiesHashMap)
			if (jexc != 0) {
				break
			}
		} else {
			l_transformInfoInterface = TransformInfoHttpFactory__s_getInstance_2__hOO(l_propertiesHashMap, l_pageContext)
			if (jexc != 0) {
				break
			}
		}
		var l_anyType int64 = jm_getInstance_2__hOO(TransformInfoObjectFactory__s_getInstance_0(), l_abeClientInformation, l_transformInfoInterface)
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_e4ba31bffc5c, "Created Transform: "), jr_strOf(jm_get_1__hS(l_propertiesHashMap, jgetf_NAME(l_transformInfoData)))), this, jgetf_GET_INSTANCE(TransformFactory__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_anyType
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c105339cf9cd, "Failed To Get Instance: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1(l_stringBuffer, jr_strOf(jm_get_1__hS(l_propertiesHashMap, jgetf_NAME(TransformInfoData__s_getInstance_0()))))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_127f0ff79487, "->TransformFactory"))
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(TransformFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_GET_INSTANCE(TransformFactory__uget_commonStrings(this)), l_e)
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
func TransformFactory__m_getInstance_2__pOO(this int64, p_abeClientInformation int64, p_transformInfoInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_90d918223764, "Creating Transform: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_a36b0d0122b9, "getInstance(TransformInfoInterface)"))
			if (jexc != 0) {
				break
			}
		}
		var l_anyType int64 = jm_getInstance_2__hOO(TransformInfoObjectFactory__s_getInstance_0(), l_abeClientInformation, l_transformInfoInterface)
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_e4ba31bffc5c, "Created Transform: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_a36b0d0122b9, "getInstance(TransformInfoInterface)"))
			if (jexc != 0) {
				break
			}
		}
		return l_anyType
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformFactory__uget_logUtil(this), jgetf_EXCEPTION(TransformFactory__uget_commonStrings(this)), this, jr_literal(&jls_a36b0d0122b9, "getInstance(TransformInfoInterface)"), l_e)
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
var jls_90d918223764 int64 = 0
var jls_ebf64d31ed7d int64 = 0
var jls_e4ba31bffc5c int64 = 0
var jls_c105339cf9cd int64 = 0
var jls_127f0ff79487 int64 = 0
var jls_a36b0d0122b9 int64 = 0

