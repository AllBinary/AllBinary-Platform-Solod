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
// jpackage org.allbinary.logic.visual.dhtml.style
// jclass StylesValidationFactory extends Object
// jfield StylesValidationFactory logUtil
var StylesValidationFactory__sinit int64 = 0
var StylesValidationFactory__sv_instance int64 = 0
func StylesValidationFactory__sget_instance() int64 {
	StylesValidationFactory__clinit()
	return StylesValidationFactory__sv_instance
	return 0
}
func StylesValidationFactory__sset_instance(v int64) int64 {
	StylesValidationFactory__clinit()
	StylesValidationFactory__sv_instance = v
	return v
	return 0
}
func StylesValidationFactory__clinit() int64 {
	if (StylesValidationFactory__sinit != 0) {
		return 0
	}
	StylesValidationFactory__sinit = 1
	Object__clinit()
	StylesValidationFactory__sv_instance = StylesValidationFactory__new_0()
	return 0
	return 0
}
func StylesValidationFactory__initFields(this int64) int64 {
	StylesValidationFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StylesValidationFactory__s_getInstance_0() int64 {
	StylesValidationFactory__clinit()
	return StylesValidationFactory__sget_instance()
	return 0
	return 0
}
func StylesValidationFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StylesValidationFactory__initFields(this)
	return 0
	return 0
}
func StylesValidationFactory__new_0() int64 {
	StylesValidationFactory__clinit()
	var this int64 = jnew(jcid_StylesValidationFactory, jsize_StylesValidationFactory)
	_ = this
	StylesValidationFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StylesValidationFactory__m_getInstance_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_nodeList int64 = jm_getElementsByTagName_1__hS(l_document, jgetf_NAME(StylesData__s_getInstance_0()))
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(StylesValidationFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_d447e7820cf9, "Style Present: "), XmlDocumentHelper__s_toString_1__hO(l_document)), this, jgetf_GET_INSTANCE(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(StylesValidationFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_fc9c4c0d3a64, "Styles Present: "), jr_strOf(jm_getLength_0(l_nodeList))), this, jgetf_GET_INSTANCE(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70095 bool = true
		_ = jfirst_N70095
		for {
			if (!jfirst_N70095) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70095 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_stylesNode int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_stylesNode
			if (jexc != 0) {
				break
			}
			var l_styleNodeList int64 = DomSearchHelper__s_getAllNodes_2__hSU(jgetf_NAME(StyleData__s_getInstance_0()), jm_getChildNodes_0(l_stylesNode))
			_ = l_styleNodeList
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(StylesValidationFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_a56a794a734d, "Number Of Style Nodes Present: "), jr_strOfLong(jm_size_0(l_styleNodeList))), this, jgetf_GET_INSTANCE(l_commonStrings))
				if (jexc != 0) {
					break
				}
			}
			{
				var l_styleNodesIndex int64 = 0
				_ = l_styleNodesIndex
				var jfirst_N70379 bool = true
				_ = jfirst_N70379
				for {
					if (!jfirst_N70379) {
						l_styleNodesIndex = ji((l_styleNodesIndex + 1))
					}
					jfirst_N70379 = false
					if (!jt(jb((l_styleNodesIndex < jm_size_0(l_styleNodeList))))) {
						break
					}
					var l_styleNode int64 = jm_get_1__hI(l_styleNodeList, l_styleNodesIndex)
					_ = l_styleNode
					if (jexc != 0) {
						break
					}
					var l_cssElementStyleNodeList int64 = DomSearchHelper__s_getAllNodes_2__hSU(jgetf_NAME(CssElementData__s_getInstance_0()), jm_getChildNodes_0(l_styleNode))
					_ = l_cssElementStyleNodeList
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(StylesValidationFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_66c005bc7107, "Number Of Element Nodes Present: "), jr_strOfLong(jm_size_0(l_cssElementStyleNodeList))), this, jgetf_GET_INSTANCE(l_commonStrings))
						if (jexc != 0) {
							break
						}
					}
					return CssElementsValidationFactory__s_getInstance_1__hO(l_cssElementStyleNodeList)
				}
			}
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(StylesValidationFactory__uget_logUtil(this), jr_literal(&jls_c0cd22a04455, "No Style Present"), this, jgetf_GET_INSTANCE(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	return BasicArrayListD__new_0()
	return 0
	return 0
}
func StylesValidationFactory__s_getInstance_1__pO(p_hashMap int64) int64 {
	StylesValidationFactory__clinit()
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_stylesDocument int64 = jm_get_1__hS(l_hashMap, NameSpaceRequestParamData__sget_DOCUMENT())
	_ = l_stylesDocument
	if (jexc != 0) {
		return 0
	}
	return jm_getInstance_1__hO(StylesValidationFactory__s_getInstance_0(), l_stylesDocument)
	return 0
	return 0
}
var jls_d447e7820cf9 int64 = 0
var jls_fc9c4c0d3a64 int64 = 0
var jls_a56a794a734d int64 = 0
var jls_66c005bc7107 int64 = 0
var jls_c0cd22a04455 int64 = 0

