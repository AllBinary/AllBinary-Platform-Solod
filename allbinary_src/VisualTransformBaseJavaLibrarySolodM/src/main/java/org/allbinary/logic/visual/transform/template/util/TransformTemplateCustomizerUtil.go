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
// jpackage org.allbinary.logic.visual.transform.template.util
// jclass TransformTemplateCustomizerUtil extends Object
// jfield TransformTemplateCustomizerUtil logUtil CUSTOMIZER_NAME BODY_VIEWNAMEKEY TITLE_VIEWNAMEKEY GLOBALS_NEW GLOBALS_INSERT GLOBALS_DELETE GLOBALS_EDIT GLOBALS_UPDATE
var TransformTemplateCustomizerUtil__sinit int64 = 0
var TransformTemplateCustomizerUtil__sv_instance int64 = 0
func TransformTemplateCustomizerUtil__sget_instance() int64 {
	TransformTemplateCustomizerUtil__clinit()
	return TransformTemplateCustomizerUtil__sv_instance
	return 0
}
func TransformTemplateCustomizerUtil__sset_instance(v int64) int64 {
	TransformTemplateCustomizerUtil__clinit()
	TransformTemplateCustomizerUtil__sv_instance = v
	return v
	return 0
}
func TransformTemplateCustomizerUtil__clinit() int64 {
	if (TransformTemplateCustomizerUtil__sinit != 0) {
		return 0
	}
	TransformTemplateCustomizerUtil__sinit = 1
	Object__clinit()
	TransformTemplateCustomizerUtil__sv_instance = TransformTemplateCustomizerUtil__new_0()
	return 0
	return 0
}
func TransformTemplateCustomizerUtil__initFields(this int64) int64 {
	TransformTemplateCustomizerUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformTemplateCustomizerUtil__s_getInstance_0() int64 {
	TransformTemplateCustomizerUtil__clinit()
	return TransformTemplateCustomizerUtil__sget_instance()
	return 0
	return 0
}
func TransformTemplateCustomizerUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformTemplateCustomizerUtil__initFields(this)
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_SPACE int64 = jgetf_SPACE(CommonSeps__s_getInstance_0())
	_ = l_SPACE
	if (jexc != 0) {
		return 0
	}
	TransformTemplateCustomizerUtil__uset_CUSTOMIZER_NAME(this, jr_concat(l_SPACE, CustomizerTransformInfoData__sget_NAME()))
	TransformTemplateCustomizerUtil__uset_BODY_VIEWNAMEKEY(this, jr_concat(l_SPACE, jgetf_VIEWNAMEKEY(BodyData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	TransformTemplateCustomizerUtil__uset_TITLE_VIEWNAMEKEY(this, jr_concat(l_SPACE, jgetf_VIEWNAMEKEY(TitleData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	TransformTemplateCustomizerUtil__uset_GLOBALS_NEW(this, jr_concat(GLOBALS2__sget_NEW(), l_SPACE))
	TransformTemplateCustomizerUtil__uset_GLOBALS_INSERT(this, jr_concat(jgetf_INSERT(l_commonStrings), l_SPACE))
	TransformTemplateCustomizerUtil__uset_GLOBALS_DELETE(this, jr_concat(jgetf_DELETE(l_commonStrings), l_SPACE))
	TransformTemplateCustomizerUtil__uset_GLOBALS_EDIT(this, jr_concat(GLOBALS2__sget_EDIT(), l_SPACE))
	TransformTemplateCustomizerUtil__uset_GLOBALS_UPDATE(this, jr_concat(jgetf_UPDATE(l_commonStrings), l_SPACE))
	return 0
	return 0
}
func TransformTemplateCustomizerUtil__new_0() int64 {
	TransformTemplateCustomizerUtil__clinit()
	var this int64 = jnew(jcid_TransformTemplateCustomizerUtil, jsize_TransformTemplateCustomizerUtil)
	_ = this
	TransformTemplateCustomizerUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformTemplateCustomizerUtil__m_getPageNameHack_2__pSS(this int64, p_viewName int64, p_storeName int64) int64 {
	var l_viewName int64 = p_viewName
	_ = l_viewName
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_SPACE int64 = jgetf_SPACE(CommonSeps__s_getInstance_0())
	_ = l_SPACE
	if (jexc != 0) {
		return 0
	}
	var l_ONE_EMPTY_STRING_ARRAY int64 = jgetf_ONE_EMPTY_STRING_ARRAY(StringUtil__s_getInstance_0())
	_ = l_ONE_EMPTY_STRING_ARRAY
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, jr_concat(l_viewName, l_SPACE)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, jr_concat(l_storeName, l_SPACE)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, TransformTemplateCustomizerUtil__uget_CUSTOMIZER_NAME(this)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, TransformTemplateCustomizerUtil__uget_BODY_VIEWNAMEKEY(this)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, TransformTemplateCustomizerUtil__uget_TITLE_VIEWNAMEKEY(this)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, TransformTemplateCustomizerUtil__uget_GLOBALS_NEW(this)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, TransformTemplateCustomizerUtil__uget_GLOBALS_INSERT(this)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, TransformTemplateCustomizerUtil__uget_GLOBALS_DELETE(this)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, TransformTemplateCustomizerUtil__uget_GLOBALS_EDIT(this)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, TransformTemplateCustomizerUtil__uget_GLOBALS_UPDATE(this)), l_ONE_EMPTY_STRING_ARRAY)
	if (jexc != 0) {
		return 0
	}
	var l_replace int64 = 0
	_ = l_replace
	var l_rootViewName int64 = jm_all_1__hS(l_replace, l_viewName)
	_ = l_rootViewName
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformTemplateCustomizerUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_b07fdb7c236e, "RootViewName for ObjectConfig: "), l_rootViewName), this, jr_literal(&jls_1bb669c68253, "getPageNameHack"))
		if (jexc != 0) {
			return 0
		}
	}
	return l_rootViewName
	return 0
	return 0
}
var jls_b07fdb7c236e int64 = 0
var jls_1bb669c68253 int64 = 0

