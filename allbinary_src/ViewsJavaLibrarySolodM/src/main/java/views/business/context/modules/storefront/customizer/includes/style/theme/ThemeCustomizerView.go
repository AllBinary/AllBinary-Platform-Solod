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
// jpackage views.business.context.modules.storefront.customizer.includes.style.theme
// jclass ThemeCustomizerView extends HttpStoreComponentView
// jfield ThemeCustomizerView logUtil validationInterface
var ThemeCustomizerView__sinit int64 = 0
func ThemeCustomizerView__clinit() int64 {
	if (ThemeCustomizerView__sinit != 0) {
		return 0
	}
	ThemeCustomizerView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func ThemeCustomizerView__initFields(this int64) int64 {
	ThemeCustomizerView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeCustomizerView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	ThemeCustomizerView__initFields(this)
	return 0
	return 0
}
func ThemeCustomizerView__new_1(p_transformInfoInterface int64) int64 {
	ThemeCustomizerView__clinit()
	var this int64 = jnew(jcid_ThemeCustomizerView, jsize_ThemeCustomizerView)
	_ = this
	ThemeCustomizerView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ThemeCustomizerView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, ThemeCustomizerView__uget_validationInterface(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeCustomizerView__m_view_0(this int64) int64 {
	for {
		jm_addDomNodeInterfaces_0(this)
		if (jexc != 0) {
			break
		}
		return HttpStoreComponentView__m_view_0(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ThemeCustomizerView__uget_logUtil(this), jgetf_EXCEPTION(ThemeCustomizerView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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

