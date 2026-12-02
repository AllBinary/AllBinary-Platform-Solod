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
// jpackage org.allbinary.animation.vector
// jclass VectorCenterGenerator extends Object
// jfield VectorCenterGenerator logUtil commonStrings minX minY maxX maxY dx dy width height
var VectorCenterGenerator__sinit int64 = 0
func VectorCenterGenerator__clinit() int64 {
	if (VectorCenterGenerator__sinit != 0) {
		return 0
	}
	VectorCenterGenerator__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func VectorCenterGenerator__initFields(this int64) int64 {
	VectorCenterGenerator__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	VectorCenterGenerator__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	VectorCenterGenerator__uset_minX(this, Integer__sget_MAX_VALUE())
	if (jexc != 0) {
		return 0
	}
	VectorCenterGenerator__uset_minY(this, Integer__sget_MAX_VALUE())
	if (jexc != 0) {
		return 0
	}
	VectorCenterGenerator__uset_maxX(this, Integer__sget_MIN_VALUE())
	if (jexc != 0) {
		return 0
	}
	VectorCenterGenerator__uset_maxY(this, Integer__sget_MIN_VALUE())
	if (jexc != 0) {
		return 0
	}
	VectorCenterGenerator__uset_dx(this, 0)
	if (jexc != 0) {
		return 0
	}
	VectorCenterGenerator__uset_dy(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func VectorCenterGenerator__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	VectorCenterGenerator__initFields(this)
	return 0
	return 0
}
func VectorCenterGenerator__new_0() int64 {
	VectorCenterGenerator__clinit()
	var this int64 = jnew(jcid_VectorCenterGenerator, jsize_VectorCenterGenerator)
	_ = this
	VectorCenterGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func VectorCenterGenerator__m_calculate_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_graphicItemArray int64 = jm_toArray_0(jm_keySet_0(l_hashMap))
	_ = l_graphicItemArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_graphicItemArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69946 bool = true
		_ = jfirst_N69946
		for {
			if (!jfirst_N69946) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69946 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_item int64 = jm_get_1__hO(l_hashMap, jr_aget(l_graphicItemArray, l_index))
			_ = l_item
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_getName_0(l_item) == LinesGraphicItem__s_getStaticName_0()))) {
				jm_getInstance_1__hU(this, jm_getPoints_0(jm_getPointsInterface_0(l_item)))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(VectorCenterGenerator__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_d0e06ba798bd, "minX: "), jr_strOfLong(VectorCenterGenerator__uget_minX(this))), jr_literal(&jls_746f2fbdfb4f, " minY: ")), jr_strOfLong(VectorCenterGenerator__uget_minY(this))), jr_literal(&jls_505f8b910ebc, " maxX: ")), jr_strOfLong(VectorCenterGenerator__uget_maxX(this))), jr_literal(&jls_f0b6da02d738, " maxY: ")), jr_strOfLong(VectorCenterGenerator__uget_maxY(this))), this, jgetf_GET_INSTANCE(VectorCenterGenerator__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_setWidth_1__hI(this, ji((VectorCenterGenerator__uget_maxX(this) - VectorCenterGenerator__uget_minX(this))))
	if (jexc != 0) {
		return 0
	}
	jm_setHeight_1__hI(this, ji((VectorCenterGenerator__uget_maxY(this) - VectorCenterGenerator__uget_minY(this))))
	if (jexc != 0) {
		return 0
	}
	var l_max int64 = jm_getWidth_0(this)
	_ = l_max
	if (jexc != 0) {
		return 0
	}
	if jt(jb((VectorCenterGenerator__u_getHeight_0(this) > l_max))) {
		l_max = jm_getHeight_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	var l_middle int64 = jidiv(l_max, 2)
	_ = l_middle
	var l_commonLabels int64 = CommonLabels__s_getInstance_0()
	_ = l_commonLabels
	if (jexc != 0) {
		return 0
	}
	var l_s int64 = jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jgetf_WIDTH_LABEL(l_commonLabels)), VectorCenterGenerator__u_getWidth_0(this)), jgetf_HEIGHT_LABEL(l_commonLabels)), VectorCenterGenerator__u_getHeight_0(this)), jr_literal(&jls_b8fde07aec8a, " max: ")), l_max), jr_literal(&jls_b273e035fea3, " middle: ")), l_middle))
	_ = l_s
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(VectorCenterGenerator__uget_logUtil(this), l_s, this, jgetf_GET_INSTANCE(VectorCenterGenerator__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_currentMiddleX int64 = ji((VectorCenterGenerator__uget_minX(this) + jidiv(jm_getWidth_0(this), 2)))
	_ = l_currentMiddleX
	if (jexc != 0) {
		return 0
	}
	var l_currentMiddleY int64 = ji((VectorCenterGenerator__uget_minY(this) + jidiv(jm_getHeight_0(this), 2)))
	_ = l_currentMiddleY
	if (jexc != 0) {
		return 0
	}
	VectorCenterGenerator__uset_dx(this, ji((l_middle - l_currentMiddleX)))
	VectorCenterGenerator__uset_dy(this, ji((l_middle - l_currentMiddleY)))
	return 0
	return 0
}
func VectorCenterGenerator__m_transform_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	jm_calculate_1__hO(this, l_hashMap)
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(VectorCenterGenerator__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_c1b1c066596c, " dx: ")), VectorCenterGenerator__uget_dx(this)), jr_literal(&jls_279bc23d1b6a, " dy: ")), VectorCenterGenerator__uget_dy(this))), this, jgetf_GET_INSTANCE(VectorCenterGenerator__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_graphicItemArray int64 = jm_toArray_0(jm_keySet_0(l_hashMap))
	_ = l_graphicItemArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_graphicItemArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71412 bool = true
		_ = jfirst_N71412
		for {
			if (!jfirst_N71412) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71412 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_item int64 = jm_get_1__hO(l_hashMap, jr_aget(l_graphicItemArray, l_index))
			_ = l_item
			if (jexc != 0) {
				break
			}
			var l_list int64 = VectorCenterGenerator__s_translate_3__hUII(jm_getPoints_0(jm_getPointsInterface_0(l_item)), VectorCenterGenerator__uget_dx(this), VectorCenterGenerator__uget_dy(this))
			_ = l_list
			if (jexc != 0) {
				break
			}
			var l_newPoints int64 = Points__new_0()
			_ = l_newPoints
			if (jexc != 0) {
				break
			}
			jm_addPoints_1__hO(l_newPoints, l_list)
			if (jexc != 0) {
				break
			}
			jm_setPointsInterface_1__hO(l_item, l_newPoints)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func VectorCenterGenerator__m_getInstance_1__pO(this int64, p_pointVector int64) int64 {
	var l_pointVector int64 = p_pointVector
	_ = l_pointVector
	for {
		var l_size int64 = jm_size_0(l_pointVector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71861 bool = true
			_ = jfirst_N71861
			for {
				if (!jfirst_N71861) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71861 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_point int64 = jm_get_1__hI(l_pointVector, l_index)
				_ = l_point
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_getX_0(l_point) < VectorCenterGenerator__uget_minX(this)))) {
					VectorCenterGenerator__uset_minX(this, jm_getX_0(l_point))
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((jm_getX_0(l_point) > VectorCenterGenerator__uget_maxX(this)))) {
					VectorCenterGenerator__uset_maxX(this, jm_getX_0(l_point))
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((jm_getY_0(l_point) < VectorCenterGenerator__uget_minY(this)))) {
					VectorCenterGenerator__uset_minY(this, jm_getY_0(l_point))
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((jm_getY_0(l_point) > VectorCenterGenerator__uget_maxY(this)))) {
					VectorCenterGenerator__uset_maxY(this, jm_getY_0(l_point))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(VectorCenterGenerator__uget_logUtil(this), jgetf_EXCEPTION(VectorCenterGenerator__uget_commonStrings(this)), this, jgetf_GET_INSTANCE(VectorCenterGenerator__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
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
func VectorCenterGenerator__s_translate_3__pOII(p_list int64, p_x int64, p_y int64) int64 {
	VectorCenterGenerator__clinit()
	var l_list int64 = p_list
	_ = l_list
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	var l_graphicsPipe int64 = BasicGraphicsPipeline__new_1(l_list)
	_ = l_graphicsPipe
	if (jexc != 0) {
		return 0
	}
	jm_createMatrix_0(l_graphicsPipe)
	if (jexc != 0) {
		return 0
	}
	jm_translate_2__hII(l_graphicsPipe, l_x, l_y)
	if (jexc != 0) {
		return 0
	}
	return jm_getMatrix_0(l_graphicsPipe)
	return 0
	return 0
}
func VectorCenterGenerator__m_getWidth_0(this int64) int64 {
	return VectorCenterGenerator__uget_width(this)
	return 0
	return 0
}
func VectorCenterGenerator__m_setWidth_1__pI(this int64, p_width int64) int64 {
	var l_width int64 = p_width
	_ = l_width
	VectorCenterGenerator__uset_width(this, l_width)
	return 0
	return 0
}
func VectorCenterGenerator__m_getHeight_0(this int64) int64 {
	return VectorCenterGenerator__uget_height(this)
	return 0
	return 0
}
func VectorCenterGenerator__m_setHeight_1__pI(this int64, p_height int64) int64 {
	var l_height int64 = p_height
	_ = l_height
	VectorCenterGenerator__uset_height(this, l_height)
	return 0
	return 0
}
var jls_d0e06ba798bd int64 = 0
var jls_746f2fbdfb4f int64 = 0
var jls_505f8b910ebc int64 = 0
var jls_f0b6da02d738 int64 = 0
var jls_b8fde07aec8a int64 = 0
var jls_b273e035fea3 int64 = 0
var jls_c1b1c066596c int64 = 0
var jls_279bc23d1b6a int64 = 0

