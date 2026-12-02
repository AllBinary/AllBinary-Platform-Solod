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
// jpackage org.allbinary.logic.visual.transform.info
// jclass TransformInfoHttpFactory extends Object
var TransformInfoHttpFactory__sinit int64 = 0
func TransformInfoHttpFactory__clinit() int64 {
	if (TransformInfoHttpFactory__sinit != 0) {
		return 0
	}
	TransformInfoHttpFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TransformInfoHttpFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func TransformInfoHttpFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttpFactory__initFields(this)
	return 0
	return 0
}
func TransformInfoHttpFactory__new_0() int64 {
	TransformInfoHttpFactory__clinit()
	var this int64 = jnew(jcid_TransformInfoHttpFactory, jsize_TransformInfoHttpFactory)
	_ = this
	TransformInfoHttpFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttpFactory__s_getInstance_2__pOO(p_propertiesHashMap int64, p_pageContext int64) int64 {
	TransformInfoHttpFactory__clinit()
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		var l_weblisketSession int64 = WeblisketSession__new_2(l_propertiesHashMap, l_pageContext)
		_ = l_weblisketSession
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), jm_getStoreName_0(l_weblisketSession)))) {
			var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(l_weblisketSession))
			_ = l_storeFrontInterface
			if (jexc != 0) {
				break
			}
			if jt(jb((l_storeFrontInterface != 0))) {
				return TransformInfoHttpStore__new_3(l_storeFrontInterface, l_propertiesHashMap, l_pageContext)
			} else {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_2117612aa394, "No StoreFront with: "), jm_getStoreName_0(l_weblisketSession))))
				if (jexc != 0) {
					break
				}
			}
		} else {
			return TransformInfoHttpContext__new_2(l_propertiesHashMap, l_pageContext)
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_7060e2fc4593, "TransformInfoFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_2117612aa394 int64 = 0
var jls_7060e2fc4593 int64 = 0

