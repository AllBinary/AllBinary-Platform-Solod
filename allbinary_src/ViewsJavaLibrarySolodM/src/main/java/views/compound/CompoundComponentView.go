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
// jpackage views.compound
// jclass CompoundComponentView extends HttpStoreComponentView
// jfield CompoundComponentView logUtil
var CompoundComponentView__sinit int64 = 0
func CompoundComponentView__clinit() int64 {
	if (CompoundComponentView__sinit != 0) {
		return 0
	}
	CompoundComponentView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func CompoundComponentView__initFields(this int64) int64 {
	CompoundComponentView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CompoundComponentView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	CompoundComponentView__initFields(this)
	return 0
	return 0
}
func CompoundComponentView__new_1(p_transformInfoInterface int64) int64 {
	CompoundComponentView__clinit()
	var this int64 = jnew(jcid_CompoundComponentView, jsize_CompoundComponentView)
	_ = this
	CompoundComponentView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CompoundComponentView__m_view_0(this int64) int64 {
	for {
		var l_success int64 = XmlDocumentHelper__s_toString_1__hU(jm_getDoc_0(this))
		_ = l_success
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_translate_1__hS(CompoundTransform__new_1(jm_getTransformInfoInterface_0(this)), l_success)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CompoundComponentView__uget_logUtil(this), jgetf_EXCEPTION(CompoundComponentView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_31561f353a43 int64 = 0

