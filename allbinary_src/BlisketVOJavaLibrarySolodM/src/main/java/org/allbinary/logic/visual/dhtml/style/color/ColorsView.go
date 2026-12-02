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
// jpackage org.allbinary.logic.visual.dhtml.style.color
// jclass ColorsView extends Object implements DomNodeInterface
// jfield ColorsView commonPhoneStrings HEXRADIX MAX delta
var ColorsView__sinit int64 = 0
func ColorsView__clinit() int64 {
	if (ColorsView__sinit != 0) {
		return 0
	}
	ColorsView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ColorsView__initFields(this int64) int64 {
	ColorsView__uset_commonPhoneStrings(this, CommonPhoneStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ColorsView__uset_HEXRADIX(this, 16)
	if (jexc != 0) {
		return 0
	}
	ColorsView__uset_MAX(this, 255)
	if (jexc != 0) {
		return 0
	}
	ColorsView__uset_delta(this, 20)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ColorsView__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ColorsView__initFields(this)
	return 0
	return 0
}
func ColorsView__new_0() int64 {
	ColorsView__clinit()
	var this int64 = jnew(jcid_ColorsView, jsize_ColorsView)
	_ = this
	ColorsView__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ColorsView__m_getColorNode_4__pOIII(this int64, p_document int64, p_redIndex int64, p_greenIndex int64, p_blueIndex int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_redIndex int64 = p_redIndex
	_ = l_redIndex
	var l_greenIndex int64 = p_greenIndex
	_ = l_greenIndex
	var l_blueIndex int64 = p_blueIndex
	_ = l_blueIndex
	var l_hexColorStringBuffer int64 = StringMaker__new_0()
	_ = l_hexColorStringBuffer
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_redIndex < ColorsView__uget_HEXRADIX(this)))) {
		jm_append_1__hS(l_hexColorStringBuffer, jgetf_ZERO(ColorsView__uget_commonPhoneStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_append_1__hS(l_hexColorStringBuffer, Integer__s_toString_2__hII(l_redIndex, ColorsView__uget_HEXRADIX(this)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_greenIndex < ColorsView__uget_HEXRADIX(this)))) {
		jm_append_1__hS(l_hexColorStringBuffer, jgetf_ZERO(ColorsView__uget_commonPhoneStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_append_1__hS(l_hexColorStringBuffer, Integer__s_toString_2__hII(l_greenIndex, ColorsView__uget_HEXRADIX(this)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_blueIndex < ColorsView__uget_HEXRADIX(this)))) {
		jm_append_1__hS(l_hexColorStringBuffer, jgetf_ZERO(ColorsView__uget_commonPhoneStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_append_1__hS(l_hexColorStringBuffer, Integer__s_toString_2__hII(l_blueIndex, ColorsView__uget_HEXRADIX(this)))
	if (jexc != 0) {
		return 0
	}
	var l_colorNode int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_NAME(ColorData__s_getInstance_0()), jm_toString_0(l_hexColorStringBuffer))
	_ = l_colorNode
	if (jexc != 0) {
		return 0
	}
	return l_colorNode
	return 0
	return 0
}
func ColorsView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_NAME(ColorsData__s_getInstance_0()), jr_literal(&jls_afa0df4c81df, "RGB Colors In Hex"))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_blackNode int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_NAME(ColorData__s_getInstance_0()), jr_literal(&jls_ff47d50f3efd, "000000"))
	_ = l_blackNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_node, l_blackNode)
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68323 bool = true
		_ = jfirst_N68323
		for {
			if (!jfirst_N68323) {
				l_index = ji((l_index + ColorsView__uget_delta(this)))
			}
			jfirst_N68323 = false
			if (!jt(jb((l_index < ColorsView__uget_MAX(this))))) {
				break
			}
			var l_hexColorStringBuffer int64 = StringMaker__new_0()
			_ = l_hexColorStringBuffer
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index < ColorsView__uget_HEXRADIX(this)))) {
				jm_append_1__hS(l_hexColorStringBuffer, jgetf_ZERO(ColorsView__uget_commonPhoneStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_hexColorStringBuffer, Integer__s_toString_2__hII(l_index, ColorsView__uget_HEXRADIX(this)))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index < ColorsView__uget_HEXRADIX(this)))) {
				jm_append_1__hS(l_hexColorStringBuffer, jgetf_ZERO(ColorsView__uget_commonPhoneStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_hexColorStringBuffer, Integer__s_toString_2__hII(l_index, ColorsView__uget_HEXRADIX(this)))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index < ColorsView__uget_HEXRADIX(this)))) {
				jm_append_1__hS(l_hexColorStringBuffer, jgetf_ZERO(ColorsView__uget_commonPhoneStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_hexColorStringBuffer, Integer__s_toString_2__hII(l_index, ColorsView__uget_HEXRADIX(this)))
			if (jexc != 0) {
				break
			}
			var l_colorNode int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_NAME(ColorData__s_getInstance_0()), jm_toString_0(l_hexColorStringBuffer))
			_ = l_colorNode
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hO(l_node, l_colorNode)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_whiteNode int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_NAME(ColorData__s_getInstance_0()), jr_literal(&jls_de88c9a5ac88, "FFFFFF"))
	_ = l_whiteNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_node, l_whiteNode)
	if (jexc != 0) {
		return 0
	}
	{
		var l_blueIndex int64 = jidiv(ColorsView__uget_MAX(this), 2)
		_ = l_blueIndex
		var jfirst_N69097 bool = true
		_ = jfirst_N69097
		for {
			if (!jfirst_N69097) {
				l_blueIndex = ji((l_blueIndex + ColorsView__uget_delta(this)))
			}
			jfirst_N69097 = false
			if (!jt(jb((l_blueIndex < ColorsView__uget_MAX(this))))) {
				break
			}
			{
				var l_greenIndex int64 = 0
				_ = l_greenIndex
				var jfirst_N69105 bool = true
				_ = jfirst_N69105
				for {
					if (!jfirst_N69105) {
						l_greenIndex = ji((l_greenIndex + ColorsView__uget_delta(this)))
					}
					jfirst_N69105 = false
					if (!jt(jb((l_greenIndex < jidiv(ColorsView__uget_MAX(this), 2))))) {
						break
					}
					{
						var l_redIndex int64 = 0
						_ = l_redIndex
						var jfirst_N69113 bool = true
						_ = jfirst_N69113
						for {
							if (!jfirst_N69113) {
								l_redIndex = ji((l_redIndex + ColorsView__uget_delta(this)))
							}
							jfirst_N69113 = false
							if (!jt(jb((l_redIndex < jidiv(ColorsView__uget_MAX(this), 2))))) {
								break
							}
							jm_appendChild_1__hO(l_node, jm_getColorNode_4__hOIII(this, l_document, l_redIndex, l_greenIndex, l_blueIndex))
							if (jexc != 0) {
								break
							}
						}
					}
					if (jexc != 0) {
						break
					}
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
	{
		var l_redIndex int64 = jidiv(ColorsView__uget_MAX(this), 2)
		_ = l_redIndex
		var jfirst_N69468 bool = true
		_ = jfirst_N69468
		for {
			if (!jfirst_N69468) {
				l_redIndex = ji((l_redIndex + ColorsView__uget_delta(this)))
			}
			jfirst_N69468 = false
			if (!jt(jb((l_redIndex < ColorsView__uget_MAX(this))))) {
				break
			}
			{
				var l_greenIndex int64 = 0
				_ = l_greenIndex
				var jfirst_N69476 bool = true
				_ = jfirst_N69476
				for {
					if (!jfirst_N69476) {
						l_greenIndex = ji((l_greenIndex + ColorsView__uget_delta(this)))
					}
					jfirst_N69476 = false
					if (!jt(jb((l_greenIndex < jidiv(ColorsView__uget_MAX(this), 2))))) {
						break
					}
					{
						var l_blueIndex int64 = 0
						_ = l_blueIndex
						var jfirst_N69484 bool = true
						_ = jfirst_N69484
						for {
							if (!jfirst_N69484) {
								l_blueIndex = ji((l_blueIndex + ColorsView__uget_delta(this)))
							}
							jfirst_N69484 = false
							if (!jt(jb((l_blueIndex < jidiv(ColorsView__uget_MAX(this), 2))))) {
								break
							}
							jm_appendChild_1__hO(l_node, jm_getColorNode_4__hOIII(this, l_document, l_redIndex, l_greenIndex, l_blueIndex))
							if (jexc != 0) {
								break
							}
						}
					}
					if (jexc != 0) {
						break
					}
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
	{
		var l_greenIndex int64 = jidiv(ColorsView__uget_MAX(this), 2)
		_ = l_greenIndex
		var jfirst_N69839 bool = true
		_ = jfirst_N69839
		for {
			if (!jfirst_N69839) {
				l_greenIndex = ji((l_greenIndex + ColorsView__uget_delta(this)))
			}
			jfirst_N69839 = false
			if (!jt(jb((l_greenIndex < ColorsView__uget_MAX(this))))) {
				break
			}
			{
				var l_redIndex int64 = 0
				_ = l_redIndex
				var jfirst_N69847 bool = true
				_ = jfirst_N69847
				for {
					if (!jfirst_N69847) {
						l_redIndex = ji((l_redIndex + ColorsView__uget_delta(this)))
					}
					jfirst_N69847 = false
					if (!jt(jb((l_redIndex < jidiv(ColorsView__uget_MAX(this), 2))))) {
						break
					}
					{
						var l_blueIndex int64 = 0
						_ = l_blueIndex
						var jfirst_N69855 bool = true
						_ = jfirst_N69855
						for {
							if (!jfirst_N69855) {
								l_blueIndex = ji((l_blueIndex + ColorsView__uget_delta(this)))
							}
							jfirst_N69855 = false
							if (!jt(jb((l_blueIndex < jidiv(ColorsView__uget_MAX(this), 2))))) {
								break
							}
							jm_appendChild_1__hO(l_node, jm_getColorNode_4__hOIII(this, l_document, l_redIndex, l_greenIndex, l_blueIndex))
							if (jexc != 0) {
								break
							}
						}
					}
					if (jexc != 0) {
						break
					}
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
	{
		var l_greenIndex int64 = 0
		_ = l_greenIndex
		var jfirst_N70210 bool = true
		_ = jfirst_N70210
		for {
			if (!jfirst_N70210) {
				l_greenIndex = ji((l_greenIndex + ji((2 * ColorsView__uget_delta(this)))))
			}
			jfirst_N70210 = false
			if (!jt(jb((l_greenIndex < ColorsView__uget_MAX(this))))) {
				break
			}
			{
				var l_redIndex int64 = 0
				_ = l_redIndex
				var jfirst_N70218 bool = true
				_ = jfirst_N70218
				for {
					if (!jfirst_N70218) {
						l_redIndex = ji((l_redIndex + ji((2 * ColorsView__uget_delta(this)))))
					}
					jfirst_N70218 = false
					if (!jt(jb((l_redIndex < ColorsView__uget_MAX(this))))) {
						break
					}
					{
						var l_blueIndex int64 = 0
						_ = l_blueIndex
						var jfirst_N70226 bool = true
						_ = jfirst_N70226
						for {
							if (!jfirst_N70226) {
								l_blueIndex = ji((l_blueIndex + ji((2 * ColorsView__uget_delta(this)))))
							}
							jfirst_N70226 = false
							if (!jt(jb((l_blueIndex < ColorsView__uget_MAX(this))))) {
								break
							}
							jm_appendChild_1__hO(l_node, jm_getColorNode_4__hOIII(this, l_document, l_redIndex, l_greenIndex, l_blueIndex))
							if (jexc != 0) {
								break
							}
						}
					}
					if (jexc != 0) {
						break
					}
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
	return l_node
	return 0
	return 0
}
var jls_afa0df4c81df int64 = 0
var jls_ff47d50f3efd int64 = 0
var jls_de88c9a5ac88 int64 = 0

