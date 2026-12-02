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
// jpackage org.allbinary.graphics.j2me.workarea.tools
// jclass LinesGraphicItem extends Object implements GraphicItemInterface
// jfield LinesGraphicItem logUtil commonStrings gameInputStrings treeNode pointTreeNodeVector currentMousePoint fulcrumPoint active theta color points
var LinesGraphicItem__sinit int64 = 0
var LinesGraphicItem__sv_RECT int64 = 0
func LinesGraphicItem__sget_RECT() int64 {
	LinesGraphicItem__clinit()
	return LinesGraphicItem__sv_RECT
	return 0
}
func LinesGraphicItem__sset_RECT(v int64) int64 {
	LinesGraphicItem__clinit()
	LinesGraphicItem__sv_RECT = v
	return v
	return 0
}
var LinesGraphicItem__sv_ARC int64 = 0
func LinesGraphicItem__sget_ARC() int64 {
	LinesGraphicItem__clinit()
	return LinesGraphicItem__sv_ARC
	return 0
}
func LinesGraphicItem__sset_ARC(v int64) int64 {
	LinesGraphicItem__clinit()
	LinesGraphicItem__sv_ARC = v
	return v
	return 0
}
var LinesGraphicItem__sv_STRING int64 = 0
func LinesGraphicItem__sget_STRING() int64 {
	LinesGraphicItem__clinit()
	return LinesGraphicItem__sv_STRING
	return 0
}
func LinesGraphicItem__sset_STRING(v int64) int64 {
	LinesGraphicItem__clinit()
	LinesGraphicItem__sv_STRING = v
	return v
	return 0
}
var LinesGraphicItem__sv_CHAR int64 = 0
func LinesGraphicItem__sget_CHAR() int64 {
	LinesGraphicItem__clinit()
	return LinesGraphicItem__sv_CHAR
	return 0
}
func LinesGraphicItem__sset_CHAR(v int64) int64 {
	LinesGraphicItem__clinit()
	LinesGraphicItem__sv_CHAR = v
	return v
	return 0
}
var LinesGraphicItem__sv_IMAGE int64 = 0
func LinesGraphicItem__sget_IMAGE() int64 {
	LinesGraphicItem__clinit()
	return LinesGraphicItem__sv_IMAGE
	return 0
}
func LinesGraphicItem__sset_IMAGE(v int64) int64 {
	LinesGraphicItem__clinit()
	LinesGraphicItem__sv_IMAGE = v
	return v
	return 0
}
var LinesGraphicItem__sv_item int64 = 0
func LinesGraphicItem__sget_item() int64 {
	LinesGraphicItem__clinit()
	return LinesGraphicItem__sv_item
	return 0
}
func LinesGraphicItem__sset_item(v int64) int64 {
	LinesGraphicItem__clinit()
	LinesGraphicItem__sv_item = v
	return v
	return 0
}
var LinesGraphicItem__sv_NAME int64 = 0
func LinesGraphicItem__sget_NAME() int64 {
	LinesGraphicItem__clinit()
	return LinesGraphicItem__sv_NAME
	return 0
}
func LinesGraphicItem__sset_NAME(v int64) int64 {
	LinesGraphicItem__clinit()
	LinesGraphicItem__sv_NAME = v
	return v
	return 0
}
func LinesGraphicItem__clinit() int64 {
	if (LinesGraphicItem__sinit != 0) {
		return 0
	}
	LinesGraphicItem__sinit = 1
	Object__clinit()
	LinesGraphicItem__sv_RECT = jr_literal(&jls_c39dac49818a, "rect")
	LinesGraphicItem__sv_ARC = jr_literal(&jls_b22cc718b207, "arc")
	LinesGraphicItem__sv_STRING = jr_literal(&jls_095d71cf1255, "string")
	LinesGraphicItem__sv_CHAR = jr_literal(&jls_24a05d168625, "char")
	LinesGraphicItem__sv_IMAGE = jr_literal(&jls_db8857fe56c1, "image")
	LinesGraphicItem__sv_item = 0
	LinesGraphicItem__sv_NAME = jr_literal(&jls_db0715bf5b1c, "Line Tool")
	return 0
	return 0
}
func LinesGraphicItem__initFields(this int64) int64 {
	LinesGraphicItem__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__uset_gameInputStrings(this, GameInputStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__uset_active(this, 0)
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__uset_theta(this, jd(0.0))
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__uset_color(this, Color__new_1(jm_intValue_0(jgetf_WHITE(BasicColorFactory__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinesGraphicItem__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__initFields(this)
	LinesGraphicItem__uset_points(this, Points__new_0())
	if (jexc != 0) {
		return 0
	}
	for {
		jm_init_0(this)
		if (jexc != 0) {
			break
		}
		LinesGraphicItem__uset_active(this, 1)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(LinesGraphicItem__uget_logUtil(this), jgetf_EXCEPTION(LinesGraphicItem__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(LinesGraphicItem__uget_commonStrings(this)), l_e)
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
func LinesGraphicItem__new_0() int64 {
	LinesGraphicItem__clinit()
	var this int64 = jnew(jcid_LinesGraphicItem, jsize_LinesGraphicItem)
	_ = this
	LinesGraphicItem__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LinesGraphicItem__init_1(this int64, p_linesNode int64) int64 {
	var l_linesNode int64 = p_linesNode
	_ = l_linesNode
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__initFields(this)
	LinesGraphicItem__uset_points(this, Points__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__uset_active(this, 0)
	var l_lineNodes int64 = jm_getWithoutTextNodes_1__hU(DomHelper__s_getInstance_0(), jm_getChildNodes_0(l_linesNode))
	_ = l_lineNodes
	if (jexc != 0) {
		return 0
	}
	var l_numberOfLines int64 = jm_size_0(l_lineNodes)
	_ = l_numberOfLines
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N77546 bool = true
		_ = jfirst_N77546
		for {
			if (!jfirst_N77546) {
				l_index = ji((l_index + 1))
			}
			jfirst_N77546 = false
			if (!jt(jb((l_index < l_numberOfLines)))) {
				break
			}
			var l_lineNode int64 = jm_get_1__hI(l_lineNodes, l_index)
			_ = l_lineNode
			if (jexc != 0) {
				break
			}
			var l_pointNodes int64 = jm_getWithoutTextNodes_1__hU(DomHelper__s_getInstance_0(), jm_getChildNodes_0(l_lineNode))
			_ = l_pointNodes
			if (jexc != 0) {
				break
			}
			var l_pointOneNode int64 = jm_searchNodeList_2__hSO(DomHelper__s_getInstance_0(), jgetf_POINTONE(PointsDomUtil__s_getInstance_0()), l_pointNodes)
			_ = l_pointOneNode
			if (jexc != 0) {
				break
			}
			jm_addPoint_1__hU(this, jm_getChildNodes_0(l_pointOneNode))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index == ji((l_numberOfLines - 1))))) {
				var l_pointTwoNode int64 = jm_searchNodeList_2__hSO(DomHelper__s_getInstance_0(), jgetf_POINTTWO(PointsDomUtil__s_getInstance_0()), l_pointNodes)
				_ = l_pointTwoNode
				if (jexc != 0) {
					break
				}
				jm_addPoint_1__hU(this, jm_getChildNodes_0(l_pointTwoNode))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_numberOfLines == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_69f303cb673e, "Lines node does not contain a line")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func LinesGraphicItem__new_1(p_linesNode int64) int64 {
	LinesGraphicItem__clinit()
	var this int64 = jnew(jcid_LinesGraphicItem, jsize_LinesGraphicItem)
	_ = this
	LinesGraphicItem__init_1(this, p_linesNode)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LinesGraphicItem__m_init_0(this int64) int64 {
	LinesGraphicItem__uset_treeNode(this, DefaultMutableTreeNode__new_1(jr_concat(jgetf_LINES(PointsDomUtil__s_getInstance_0()), jr_strOfLong(LinesGraphicItem__sget_item()))))
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__sset_item(ji((LinesGraphicItem__sget_item() + 1)))
	jm_init_0(LinesGraphicItem__uget_points(this))
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__uset_pointTreeNodeVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__uset_fulcrumPoint(this, jm_createXY_2__hII(PointFactory__s_getInstance_0(), 0, 0))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinesGraphicItem__m_translate_2__pII(this int64, p_x int64, p_y int64) int64 {
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_concat(jr_literal(&jls_6a020c6c8492, "Translating: "), jr_strOf(jm_getPoints_0(LinesGraphicItem__uget_points(this)))))
	if (jexc != 0) {
		return 0
	}
	var l_basicGraphicsPipeline int64 = BasicGraphicsPipeline__new_1(jm_getPoints_0(LinesGraphicItem__uget_points(this)))
	_ = l_basicGraphicsPipeline
	if (jexc != 0) {
		return 0
	}
	jm_translate_2__hII(l_basicGraphicsPipeline, l_x, l_y)
	if (jexc != 0) {
		return 0
	}
	LinesGraphicItem__uset_points(this, Points__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_addPoints_1__hU(LinesGraphicItem__uget_points(this), jm_getMatrix_0(l_basicGraphicsPipeline))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinesGraphicItem__m_setRotate_1__pD(this int64, p_theta int64) int64 {
	var l_theta int64 = p_theta
	_ = l_theta
	for jt(jb((jf(l_theta) > jf(jd((jf(jd(2.0)) * jf(Math__sget_PI()))))))) {
		l_theta = jd((jf(l_theta) - jf(jd((jf(jd(2.0)) * jf(Math__sget_PI()))))))
	}
	for jt(jb((jf(l_theta) < jf(jd(0.0))))) {
		l_theta = jd((jf(l_theta) + jf(jd((jf(jd(2.0)) * jf(Math__sget_PI()))))))
	}
	LinesGraphicItem__uset_theta(this, l_theta)
	return 0
	return 0
}
func LinesGraphicItem__m_addRotate_1__pD(this int64, p_theta int64) int64 {
	var l_theta int64 = p_theta
	_ = l_theta
	jm_setRotate_1__hD(this, jd((jf(LinesGraphicItem__uget_theta(this)) + jf(l_theta))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinesGraphicItem__m_setAngle_1__pD(this int64, p_angle int64) int64 {
	var l_angle int64 = p_angle
	_ = l_angle
	jm_setRotate_1__hD(this, Math__s_toRadians_1(l_angle))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinesGraphicItem__m_addAngle_1__pD(this int64, p_angle int64) int64 {
	var l_angle int64 = p_angle
	_ = l_angle
	jm_setRotate_1__hD(this, jd((jf(LinesGraphicItem__uget_theta(this)) + jf(Math__s_toRadians_1(l_angle)))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinesGraphicItem__m_getTreeNode_0(this int64) int64 {
	return LinesGraphicItem__uget_treeNode(this)
	return 0
	return 0
}
func LinesGraphicItem__m_getName_0(this int64) int64 {
	return LinesGraphicItem__sget_NAME()
	return 0
	return 0
}
func LinesGraphicItem__s_getStaticName_0() int64 {
	LinesGraphicItem__clinit()
	return LinesGraphicItem__sget_NAME()
	return 0
	return 0
}
func LinesGraphicItem__m_addPoint_1__pO(this int64, p_pointNodes int64) int64 {
	var l_pointNodes int64 = p_pointNodes
	_ = l_pointNodes
	var l_list int64 = jm_getWithoutTextNodes_1__hO(DomHelper__s_getInstance_0(), l_pointNodes)
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_xNode int64 = jm_searchNodeList_2__hSO(DomHelper__s_getInstance_0(), jgetf_X(PositionStrings__s_getInstance_0()), l_list)
	_ = l_xNode
	if (jexc != 0) {
		return 0
	}
	var l_xTextNode int64 = jm_getFirstChild_0(l_xNode)
	_ = l_xTextNode
	if (jexc != 0) {
		return 0
	}
	var l_xInteger int64 = Integer__new_1(jm_getNodeValue_0(l_xTextNode))
	_ = l_xInteger
	if (jexc != 0) {
		return 0
	}
	var l_yNode int64 = jm_searchNodeList_2__hSO(DomHelper__s_getInstance_0(), jgetf_Y(PositionStrings__s_getInstance_0()), l_list)
	_ = l_yNode
	if (jexc != 0) {
		return 0
	}
	var l_yTextNode int64 = jm_getFirstChild_0(l_yNode)
	_ = l_yTextNode
	if (jexc != 0) {
		return 0
	}
	var l_yInteger int64 = Integer__new_1(jm_getNodeValue_0(l_yTextNode))
	_ = l_yInteger
	if (jexc != 0) {
		return 0
	}
	var l_point int64 = jm_createXY_2__hII(PointFactory__s_getInstance_0(), jm_intValue_0(l_xInteger), jm_intValue_0(l_yInteger))
	_ = l_point
	if (jexc != 0) {
		return 0
	}
	jm_addPoint_1__hO(this, l_point)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinesGraphicItem__m_addPoint_1__pO(this int64, p_point int64) int64 {
	var l_point int64 = p_point
	_ = l_point
	jm_add_1__hO(jm_getPoints_0(LinesGraphicItem__uget_points(this)), l_point)
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(LinesGraphicItem__uget_logUtil(this), jm_toString_0(l_point), this, jr_literal(&jls_03769e38b7d0, "addPoint"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(LinesGraphicItem__uget_pointTreeNodeVector(this), DefaultMutableTreeNode__new_1(jm_toString_0(l_point)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(LinesGraphicItem__uget_treeNode(this), jm_get_1__hI(LinesGraphicItem__uget_pointTreeNodeVector(this), ji((jm_size_0(LinesGraphicItem__uget_pointTreeNodeVector(this)) - 1))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinesGraphicItem__m_removePoint_0(this int64) int64 {
	var l_point int64 = 0
	_ = l_point
	if jt(jb((jm_getSize_0(LinesGraphicItem__uget_points(this)) > 0))) {
		var l_lastPoint int64 = ji((jm_getSize_0(LinesGraphicItem__uget_points(this)) - 1))
		_ = l_lastPoint
		if (jexc != 0) {
			return 0
		}
		l_point = jm_removeAt_1__hI(jm_getPoints_0(LinesGraphicItem__uget_points(this)), l_lastPoint)
		if (jexc != 0) {
			return 0
		}
		var l_index int64 = ji((jm_size_0(LinesGraphicItem__uget_pointTreeNodeVector(this)) - 1))
		_ = l_index
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_index > 0))) {
			jm_remove_1__hO(LinesGraphicItem__uget_treeNode(this), jm_get_1__hI(LinesGraphicItem__uget_pointTreeNodeVector(this), l_index))
			if (jexc != 0) {
				return 0
			}
			jm_removeAt_1(LinesGraphicItem__uget_pointTreeNodeVector(this), l_index)
			if (jexc != 0) {
				return 0
			}
		}
	}
	return l_point
	return 0
	return 0
}
func LinesGraphicItem__m_isActive_0(this int64) int64 {
	return LinesGraphicItem__uget_active(this)
	return 0
	return 0
}
func LinesGraphicItem__m_deactivate_0(this int64) int64 {
	LinesGraphicItem__uset_active(this, 0)
	return 0
	return 0
}
func LinesGraphicItem__m_activate_0(this int64) int64 {
	LinesGraphicItem__uset_active(this, 1)
	return 0
	return 0
}
func LinesGraphicItem__m_duplicatePoints_1__pO(this int64, p_list int64) int64 {
	var l_list int64 = p_list
	_ = l_list
	var l_size int64 = jm_size_0(l_list)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N80879 bool = true
		_ = jfirst_N80879
		for {
			if (!jfirst_N80879) {
				l_index = ji((l_index + 1))
			}
			jfirst_N80879 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_point int64 = jm_get_1__hI(l_list, l_index)
			_ = l_point
			if (jexc != 0) {
				break
			}
			if jt(jb((l_point != 0))) {
				jm_add_1__hU(jm_getPoints_0(LinesGraphicItem__uget_points(this)), jm_createXY_2__hII(PointFactory__s_getInstance_0(), jm_getX_0(l_point), jm_getY_0(l_point)))
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(LinesGraphicItem__uget_pointTreeNodeVector(this), DefaultMutableTreeNode__new_1(jm_toString_0(l_point)))
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(LinesGraphicItem__uget_treeNode(this), jm_get_1__hI(LinesGraphicItem__uget_pointTreeNodeVector(this), ji((jm_size_0(LinesGraphicItem__uget_pointTreeNodeVector(this)) - 1))))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinesGraphicItem__m_duplicate_0(this int64) int64 {
	var l_linesGraphicItem int64 = LinesGraphicItem__new_0()
	_ = l_linesGraphicItem
	if (jexc != 0) {
		return 0
	}
	jm_duplicatePoints_1__hU(l_linesGraphicItem, jm_getPoints_0(LinesGraphicItem__uget_points(this)))
	if (jexc != 0) {
		return 0
	}
	jm_deactivate_0(l_linesGraphicItem)
	if (jexc != 0) {
		return 0
	}
	return l_linesGraphicItem
	return 0
	return 0
}
func LinesGraphicItem__m_getAngle_0(this int64) int64 {
	return Math__s_toDegrees_1(LinesGraphicItem__uget_theta(this))
	return 0
	return 0
}
func LinesGraphicItem__m_setFulcrumPoint_1__pO(this int64, p_point int64) int64 {
	var l_point int64 = p_point
	_ = l_point
	LinesGraphicItem__uset_fulcrumPoint(this, l_point)
	return 0
	return 0
}
func LinesGraphicItem__m_paint_5__pOOOII(this int64, p_g int64, p_canvasAngle int64, p_dimension int64, p_x int64, p_y int64) int64 {
	var l_g int64 = p_g
	_ = l_g
	var l_canvasAngle int64 = p_canvasAngle
	_ = l_canvasAngle
	var l_dimension int64 = p_dimension
	_ = l_dimension
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	for {
		var l_graphics int64 = l_g
		_ = l_graphics
		jm_setColor_1__hO(l_graphics, LinesGraphicItem__u_getColor_0(this))
		if (jexc != 0) {
			break
		}
		jm_setStroke_1__hO(l_graphics, BasicStroke__new_1(l_x))
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jm_isActive_0(this)) && jt(jb((LinesGraphicItem__uget_currentMousePoint(this) != 0)))))) {
			jm_add_1__hO(jm_getPoints_0(LinesGraphicItem__uget_points(this)), LinesGraphicItem__uget_currentMousePoint(this))
			if (jexc != 0) {
				break
			}
		}
		var l_tempPointVector int64 = jm_doTransforms_3__hUOU(PointsUtil__s_getInstance_0(), jm_getPoints_0(LinesGraphicItem__uget_points(this)), l_canvasAngle, jm_createXY_2__hII(PointFactory__s_getInstance_0(), jm_getWidth_0(l_dimension), jm_getHeight_0(l_dimension)))
		_ = l_tempPointVector
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jm_isActive_0(this)) && jt(jb((LinesGraphicItem__uget_currentMousePoint(this) != 0)))))) {
			LinesGraphicItem__uset_currentMousePoint(this, jm_removeAt_1__hI(jm_getPoints_0(LinesGraphicItem__uget_points(this)), ji((jm_getSize_0(LinesGraphicItem__uget_points(this)) - 1))))
			if (jexc != 0) {
				break
			}
		}
		var l_size int64 = jm_size_0(l_tempPointVector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		var l_firstPoint int64 = 0
		_ = l_firstPoint
		if jt(jb((l_size > 0))) {
			l_firstPoint = jm_get_1__hI(l_tempPointVector, 0)
			if (jexc != 0) {
				break
			}
		}
		{
			var l_index int64 = 1
			_ = l_index
			var jfirst_N82275 bool = true
			_ = jfirst_N82275
			for {
				if (!jfirst_N82275) {
					l_index = ji((l_index + 1))
				}
				jfirst_N82275 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_secondPoint int64 = jm_get_1__hI(l_tempPointVector, l_index)
				_ = l_secondPoint
				if (jexc != 0) {
					break
				}
				jm_drawLine_4__hIIII(l_graphics, ji(((ji((jm_getX_0(l_firstPoint) * l_x))) - (jidiv(l_x, 4)))), ji(((ji((jm_getY_0(l_firstPoint) * l_y))) - (jidiv(l_y, 4)))), ji(((ji((jm_getX_0(l_secondPoint) * l_x))) - (jidiv(l_x, 4)))), ji(((ji((jm_getY_0(l_secondPoint) * l_y))) - (jidiv(l_y, 4)))))
				if (jexc != 0) {
					break
				}
				l_firstPoint = l_secondPoint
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
		jm_put_4__hSOSU(LinesGraphicItem__uget_logUtil(this), jgetf_EXCEPTION(LinesGraphicItem__uget_commonStrings(this)), this, jr_literal(&jls_9cb38540bc95, "mouseMoved"), l_e)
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
func LinesGraphicItem__m_toDom_1__pO(this int64, p_canvasDom int64) int64 {
	var l_canvasDom int64 = p_canvasDom
	_ = l_canvasDom
	return jm_toDom_2__hOU(PointsDomUtil__s_getInstance_0(), l_canvasDom, jm_getPoints_0(LinesGraphicItem__uget_points(this)))
	return 0
	return 0
}
func LinesGraphicItem__m_isValid_0(this int64) int64 {
	return jm_isValid_0(LinesGraphicItem__uget_points(this))
	return 0
	return 0
}
func LinesGraphicItem__m_getPointsInterface_0(this int64) int64 {
	return LinesGraphicItem__uget_points(this)
	return 0
	return 0
}
func LinesGraphicItem__m_setPointsInterface_1__pO(this int64, p_points int64) int64 {
	var l_points int64 = p_points
	_ = l_points
	LinesGraphicItem__uset_points(this, l_points)
	return 0
	return 0
}
func LinesGraphicItem__m_getColor_0(this int64) int64 {
	return LinesGraphicItem__uget_color(this)
	return 0
	return 0
}
func LinesGraphicItem__m_setColor_1__pO(this int64, p_color int64) int64 {
	var l_color int64 = p_color
	_ = l_color
	LinesGraphicItem__uset_color(this, l_color)
	return 0
	return 0
}
func LinesGraphicItem__m_mouseClicked_3__pOII(this int64, p_mouseEvent int64, p_x int64, p_y int64) int64 {
	var l_mouseEvent int64 = p_mouseEvent
	_ = l_mouseEvent
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	for {
		var l_mousePoint int64 = jm_createXY_2__hII(PointFactory__s_getInstance_0(), jgetf_x(jm_getPoint_0(l_mouseEvent)), jgetf_y(jm_getPoint_0(l_mouseEvent)))
		_ = l_mousePoint
		if (jexc != 0) {
			break
		}
		if jt(jb(((((jm_getModifiers_0(l_mouseEvent) & jgetf_BUTTON1_MASK(l_mouseEvent)))) == jgetf_BUTTON1_MASK(l_mouseEvent)))) {
			var l_point int64 = jm_createXY_2__hII(PointFactory__s_getInstance_0(), jidiv(jm_getX_0(l_mousePoint), l_x), jidiv(jm_getY_0(l_mousePoint), l_y))
			_ = l_point
			if (jexc != 0) {
				break
			}
			jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_concat(jr_literal(&jls_c2fb3de25e88, "Line Point Added: "), jm_toString_0(l_point)))
			if (jexc != 0) {
				break
			}
			jm_addPoint_1__hO(this, l_point)
			if (jexc != 0) {
				break
			}
		} else if jt(jb(((((jm_getModifiers_0(l_mouseEvent) & jgetf_BUTTON3_MASK(l_mouseEvent)))) == jgetf_BUTTON3_MASK(l_mouseEvent)))) {
			jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_literal(&jls_dbd943f62c7f, "Line Point Removed"))
			if (jexc != 0) {
				break
			}
			jm_removePoint_0(this)
			if (jexc != 0) {
				break
			}
		}
		LinesGraphicItem__uset_currentMousePoint(this, l_mousePoint)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(LinesGraphicItem__uget_logUtil(this), jgetf_EXCEPTION(LinesGraphicItem__uget_commonStrings(this)), this, jr_literal(&jls_9cb38540bc95, "mouseMoved"), l_e)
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
func LinesGraphicItem__m_mouseEntered_1__pO(this int64, p_mouseEvent int64) int64 {
	var l_mouseEvent int64 = p_mouseEvent
	_ = l_mouseEvent
	return 0
	return 0
}
func LinesGraphicItem__m_mouseExited_1__pO(this int64, p_mouseEvent int64) int64 {
	var l_mouseEvent int64 = p_mouseEvent
	_ = l_mouseEvent
	return 0
	return 0
}
func LinesGraphicItem__m_mousePressed_3__pOII(this int64, p_mouseEvent int64, p_xPixelsPerCell int64, p_yPixelsPerCell int64) int64 {
	var l_mouseEvent int64 = p_mouseEvent
	_ = l_mouseEvent
	var l_xPixelsPerCell int64 = p_xPixelsPerCell
	_ = l_xPixelsPerCell
	var l_yPixelsPerCell int64 = p_yPixelsPerCell
	_ = l_yPixelsPerCell
	return 0
	return 0
}
func LinesGraphicItem__m_mouseReleased_3__pOII(this int64, p_mouseEvent int64, p_xPixelsPerCell int64, p_yPixelsPerCell int64) int64 {
	var l_mouseEvent int64 = p_mouseEvent
	_ = l_mouseEvent
	var l_xPixelsPerCell int64 = p_xPixelsPerCell
	_ = l_xPixelsPerCell
	var l_yPixelsPerCell int64 = p_yPixelsPerCell
	_ = l_yPixelsPerCell
	return 0
	return 0
}
func LinesGraphicItem__m_mouseDragged_3__pOII(this int64, p_mouseEvent int64, p_xPixelsPerCell int64, p_yPixelsPerCell int64) int64 {
	var l_mouseEvent int64 = p_mouseEvent
	_ = l_mouseEvent
	var l_xPixelsPerCell int64 = p_xPixelsPerCell
	_ = l_xPixelsPerCell
	var l_yPixelsPerCell int64 = p_yPixelsPerCell
	_ = l_yPixelsPerCell
	return 0
	return 0
}
func LinesGraphicItem__m_mouseMoved_3__pOII(this int64, p_mouseEvent int64, p_x int64, p_y int64) int64 {
	var l_mouseEvent int64 = p_mouseEvent
	_ = l_mouseEvent
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	for {
		var l_mousePoint int64 = jm_createXY_2__hII(PointFactory__s_getInstance_0(), jgetf_x(jm_getPoint_0(l_mouseEvent)), jgetf_y(jm_getPoint_0(l_mouseEvent)))
		_ = l_mousePoint
		if (jexc != 0) {
			break
		}
		var l_point int64 = jm_createXY_2__hII(PointFactory__s_getInstance_0(), jidiv(jm_getX_0(l_mousePoint), l_x), jidiv(jm_getY_0(l_mousePoint), l_y))
		_ = l_point
		if (jexc != 0) {
			break
		}
		LinesGraphicItem__uset_currentMousePoint(this, l_point)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(LinesGraphicItem__uget_logUtil(this), jgetf_EXCEPTION(LinesGraphicItem__uget_commonStrings(this)), this, jr_literal(&jls_9cb38540bc95, "mouseMoved"), l_e)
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
func LinesGraphicItem__m_keyPressed_1__pO(this int64, p_keyEvent int64) int64 {
	var l_keyEvent int64 = p_keyEvent
	_ = l_keyEvent
	for {
		var l_keyCode int64 = jm_getKeyCode_0(l_keyEvent)
		_ = l_keyCode
		if (jexc != 0) {
			break
		}
		if jt(jb((l_keyCode == jgetf_VK_ESCAPE(l_keyEvent)))) {
			jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_literal(&jls_ee8d34a1edc8, "Deactivated"))
			if (jexc != 0) {
				break
			}
			jm_deactivate_0(this)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((l_keyCode == jgetf_VK_UP(l_keyEvent)))) {
			jm_translate_2__hII(this, 0, ((-1)))
			if (jexc != 0) {
				break
			}
		} else if jt(jb((l_keyCode == jgetf_VK_DOWN(l_keyEvent)))) {
			jm_translate_2__hII(this, 0, 1)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((l_keyCode == jgetf_VK_LEFT(l_keyEvent)))) {
			jm_translate_2__hII(this, ((-1)), 0)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((l_keyCode == jgetf_VK_RIGHT(l_keyEvent)))) {
			jm_translate_2__hII(this, 1, 0)
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOUU(LinesGraphicItem__uget_logUtil(this), jgetf_EXCEPTION(LinesGraphicItem__uget_commonStrings(this)), this, jgetf_KEY_PRESSED(LinesGraphicItem__uget_gameInputStrings(this)), l_e)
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
func LinesGraphicItem__m_keyReleased_1__pO(this int64, p_keyEvent int64) int64 {
	var l_keyEvent int64 = p_keyEvent
	_ = l_keyEvent
	return 0
	return 0
}
func LinesGraphicItem__m_keyTyped_1__pO(this int64, p_keyEvent int64) int64 {
	var l_keyEvent int64 = p_keyEvent
	_ = l_keyEvent
	return 0
	return 0
}
var jls_c39dac49818a int64 = 0
var jls_b22cc718b207 int64 = 0
var jls_095d71cf1255 int64 = 0
var jls_24a05d168625 int64 = 0
var jls_db8857fe56c1 int64 = 0
var jls_db0715bf5b1c int64 = 0
var jls_69f303cb673e int64 = 0
var jls_6a020c6c8492 int64 = 0
var jls_03769e38b7d0 int64 = 0
var jls_9cb38540bc95 int64 = 0
var jls_c2fb3de25e88 int64 = 0
var jls_dbd943f62c7f int64 = 0
var jls_ee8d34a1edc8 int64 = 0

