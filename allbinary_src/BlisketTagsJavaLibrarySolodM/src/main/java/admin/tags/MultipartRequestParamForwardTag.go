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
// jpackage admin.tags
// jclass MultipartRequestParamForwardTag extends CustomTagSupport
// jfield MultipartRequestParamForwardTag page command paramVector
var MultipartRequestParamForwardTag__sinit int64 = 0
func MultipartRequestParamForwardTag__clinit() int64 {
	if (MultipartRequestParamForwardTag__sinit != 0) {
		return 0
	}
	MultipartRequestParamForwardTag__sinit = 1
	CustomTagSupport__clinit()
	return 0
	return 0
}
func MultipartRequestParamForwardTag__initFields(this int64) int64 {
	return 0
	return 0
}
func MultipartRequestParamForwardTag__init_0(this int64) int64 {
	CustomTagSupport__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MultipartRequestParamForwardTag__initFields(this)
	return 0
}
func MultipartRequestParamForwardTag__new_0() int64 {
	MultipartRequestParamForwardTag__clinit()
	var this int64 = jnew(jcid_MultipartRequestParamForwardTag, jsize_MultipartRequestParamForwardTag)
	_ = this
	MultipartRequestParamForwardTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MultipartRequestParamForwardTag__m_setPage_1__pS(this int64, p_page int64) int64 {
	var l_page int64 = p_page
	_ = l_page
	MultipartRequestParamForwardTag__uset_page(this, l_page)
	return 0
	return 0
}
func MultipartRequestParamForwardTag__m_setCommand_1__pS(this int64, p_command int64) int64 {
	var l_command int64 = p_command
	_ = l_command
	MultipartRequestParamForwardTag__uset_command(this, l_command)
	return 0
	return 0
}
func MultipartRequestParamForwardTag__m_setParamVector_1__pO(this int64, p_paramVector int64) int64 {
	var l_paramVector int64 = p_paramVector
	_ = l_paramVector
	MultipartRequestParamForwardTag__uset_paramVector(this, l_paramVector)
	return 0
	return 0
}
func MultipartRequestParamForwardTag__m_doStartTag_0(this int64) int64 {
	for {
		var l_parentTag int64 = jm_getParent_0(this)
		_ = l_parentTag
		if (jexc != 0) {
			break
		}
		jm_isValid_2__hOO(ParentInventoryTagHelper__s_getInstance_0(), this, l_parentTag)
		if (jexc != 0) {
			break
		}
		var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_hashMap
		if (jexc != 0) {
			break
		}
		jm_put_2__hSO(l_hashMap, AbTagData__sget_PARENT(), l_parentTag)
		if (jexc != 0) {
			break
		}
		var l_multipartRequestParamForwardHelper int64 = MultipartRequestParamForwardHelper__new_5(l_parentTag, MultipartRequestParamForwardTag__uget_page(this), MultipartRequestParamForwardTag__uget_command(this), MultipartRequestParamForwardTag__uget_paramVector(this), MultipartRequestParamForwardTag__uget_pageContext(this))
		_ = l_multipartRequestParamForwardHelper
		if (jexc != 0) {
			break
		}
		jm_forward_0(l_multipartRequestParamForwardHelper)
		if (jexc != 0) {
			break
		}
		return Tag__sget_SKIP_BODY()
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(MultipartRequestParamForwardTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return Tag__sget_SKIP_BODY()
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(MultipartRequestParamForwardTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return Tag__sget_SKIP_BODY()
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

