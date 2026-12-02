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
// jpackage org.allbinary.graphics.j2me.workarea.canvas
// jclass CanvasDom extends Object
// jfield CanvasDom graphicsStrings graphicItemHashMap angle dimension grid
var CanvasDom__sinit int64 = 0
var CanvasDom__sv_FRAME int64 = 0
func CanvasDom__sget_FRAME() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_FRAME
	return 0
}
func CanvasDom__sset_FRAME(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_FRAME = v
	return v
	return 0
}
var CanvasDom__sv_ROTATE int64 = 0
func CanvasDom__sget_ROTATE() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_ROTATE
	return 0
}
func CanvasDom__sset_ROTATE(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_ROTATE = v
	return v
	return 0
}
var CanvasDom__sv_SIZE int64 = 0
func CanvasDom__sget_SIZE() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_SIZE
	return 0
}
func CanvasDom__sset_SIZE(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_SIZE = v
	return v
	return 0
}
var CanvasDom__sv_X int64 = 0
func CanvasDom__sget_X() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_X
	return 0
}
func CanvasDom__sset_X(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_X = v
	return v
	return 0
}
var CanvasDom__sv_Y int64 = 0
func CanvasDom__sget_Y() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_Y
	return 0
}
func CanvasDom__sset_Y(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_Y = v
	return v
	return 0
}
var CanvasDom__sv_ZOOM int64 = 0
func CanvasDom__sget_ZOOM() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_ZOOM
	return 0
}
func CanvasDom__sset_ZOOM(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_ZOOM = v
	return v
	return 0
}
var CanvasDom__sv_GRID int64 = 0
func CanvasDom__sget_GRID() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_GRID
	return 0
}
func CanvasDom__sset_GRID(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_GRID = v
	return v
	return 0
}
var CanvasDom__sv_ENABLED int64 = 0
func CanvasDom__sget_ENABLED() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_ENABLED
	return 0
}
func CanvasDom__sset_ENABLED(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_ENABLED = v
	return v
	return 0
}
var CanvasDom__sv_POSSIBLE int64 = 0
func CanvasDom__sget_POSSIBLE() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_POSSIBLE
	return 0
}
func CanvasDom__sset_POSSIBLE(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_POSSIBLE = v
	return v
	return 0
}
var CanvasDom__sv_GRAPHICITEMS int64 = 0
func CanvasDom__sget_GRAPHICITEMS() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_GRAPHICITEMS
	return 0
}
func CanvasDom__sset_GRAPHICITEMS(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_GRAPHICITEMS = v
	return v
	return 0
}
var CanvasDom__sv_REAL_SIZE int64 = 0
func CanvasDom__sget_REAL_SIZE() int64 {
	CanvasDom__clinit()
	return CanvasDom__sv_REAL_SIZE
	return 0
}
func CanvasDom__sset_REAL_SIZE(v int64) int64 {
	CanvasDom__clinit()
	CanvasDom__sv_REAL_SIZE = v
	return v
	return 0
}
func CanvasDom__clinit() int64 {
	if (CanvasDom__sinit != 0) {
		return 0
	}
	CanvasDom__sinit = 1
	Object__clinit()
	CanvasDom__sv_FRAME = jr_literal(&jls_5c75529f608c, "frame")
	CanvasDom__sv_ROTATE = jr_literal(&jls_e787499596f6, "rotate")
	CanvasDom__sv_SIZE = jr_literal(&jls_1eb3b08a3470, "size")
	CanvasDom__sv_X = jr_literal(&jls_28ad8ec75972, "X")
	CanvasDom__sv_Y = jr_literal(&jls_0c80fd9a9295, "Y")
	CanvasDom__sv_ZOOM = jr_literal(&jls_815f610abd2b, "zoom")
	CanvasDom__sv_GRID = jr_literal(&jls_8d5a23b07018, "grid")
	CanvasDom__sv_ENABLED = jr_literal(&jls_98914ee14a80, "enabled")
	CanvasDom__sv_POSSIBLE = jr_literal(&jls_12935a0d855e, "possible")
	CanvasDom__sv_GRAPHICITEMS = jr_literal(&jls_a13e1ab9c434, "graphicItems")
	CanvasDom__sv_REAL_SIZE = jr_literal(&jls_c88269f31458, "realSize")
	return 0
	return 0
}
func CanvasDom__initFields(this int64) int64 {
	CanvasDom__uset_graphicsStrings(this, GraphicsStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CanvasDom__init_1(this int64, p_canvasNode int64) int64 {
	var l_canvasNode int64 = p_canvasNode
	_ = l_canvasNode
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CanvasDom__initFields(this)
	CanvasDom__uset_grid(this, Grid__new_0())
	if (jexc != 0) {
		return 0
	}
	jsetf_grid(CanvasDom__uget_grid(this), jm_createXY_2__hII(PointFactory__s_getInstance_0(), 0, 0))
	if (jexc != 0) {
		return 0
	}
	CanvasDom__uset_dimension(this, IntegerDimension__new_2(0, 0))
	if (jexc != 0) {
		return 0
	}
	var l_name int64 = jm_getNodeName_0(l_canvasNode)
	_ = l_name
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_compareTo_1__hS(l_name, CanvasDom__sget_FRAME()) == 0))) {
		CanvasDom__uset_graphicItemHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
		if (jexc != 0) {
			return 0
		}
		var l_angleNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_ROTATE(this), jm_getChildNodes_0(l_canvasNode))
		_ = l_angleNode
		if (jexc != 0) {
			return 0
		}
		var l_angleTextNode int64 = jm_getFirstChild_0(l_angleNode)
		_ = l_angleTextNode
		if (jexc != 0) {
			return 0
		}
		var l_angle int64 = jm_doubleValue_0(Double__new_1(jm_getNodeValue_0(l_angleTextNode)))
		_ = l_angle
		if (jexc != 0) {
			return 0
		}
		jm_setAngle_1__hD(this, l_angle)
		if (jexc != 0) {
			return 0
		}
		var l_sizeNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_SIZE(this), jm_getChildNodes_0(l_canvasNode))
		_ = l_sizeNode
		if (jexc != 0) {
			return 0
		}
		var l_xNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_X(this), jm_getChildNodes_0(l_sizeNode))
		_ = l_xNode
		if (jexc != 0) {
			return 0
		}
		var l_xTextNode int64 = jm_getFirstChild_0(l_xNode)
		_ = l_xTextNode
		if (jexc != 0) {
			return 0
		}
		var l_x int64 = jm_intValue_0(Integer__new_1(jm_getNodeValue_0(l_xTextNode)))
		_ = l_x
		if (jexc != 0) {
			return 0
		}
		var l_yNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_Y(this), jm_getChildNodes_0(l_sizeNode))
		_ = l_yNode
		if (jexc != 0) {
			return 0
		}
		var l_yTextNode int64 = jm_getFirstChild_0(l_yNode)
		_ = l_yTextNode
		if (jexc != 0) {
			return 0
		}
		var l_y int64 = jm_intValue_0(Integer__new_1(jm_getNodeValue_0(l_yTextNode)))
		_ = l_y
		if (jexc != 0) {
			return 0
		}
		jm_setWorkArea_2__hII(this, l_x, l_y)
		if (jexc != 0) {
			return 0
		}
		var l_zoomNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_ZOOM(this), jm_getChildNodes_0(l_canvasNode))
		_ = l_zoomNode
		if (jexc != 0) {
			return 0
		}
		var l_zoomTextNode int64 = jm_getFirstChild_0(l_zoomNode)
		_ = l_zoomTextNode
		if (jexc != 0) {
			return 0
		}
		jm_setZoom_1__hI(CanvasDom__uget_grid(this), jm_intValue_0(Integer__new_1(jm_getNodeValue_0(l_zoomTextNode))))
		if (jexc != 0) {
			return 0
		}
		var l_gridNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_GRID(this), jm_getChildNodes_0(l_canvasNode))
		_ = l_gridNode
		if (jexc != 0) {
			return 0
		}
		var l_gridSizeNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_SIZE(this), jm_getChildNodes_0(l_gridNode))
		_ = l_gridSizeNode
		if (jexc != 0) {
			return 0
		}
		var l_gridXNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_X(this), jm_getChildNodes_0(l_gridSizeNode))
		_ = l_gridXNode
		if (jexc != 0) {
			return 0
		}
		var l_gridXTextNode int64 = jm_getFirstChild_0(l_gridXNode)
		_ = l_gridXTextNode
		if (jexc != 0) {
			return 0
		}
		var l_gridX int64 = jm_intValue_0(Integer__new_1(jm_getNodeValue_0(l_gridXTextNode)))
		_ = l_gridX
		if (jexc != 0) {
			return 0
		}
		var l_gridYNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_Y(this), jm_getChildNodes_0(l_gridSizeNode))
		_ = l_gridYNode
		if (jexc != 0) {
			return 0
		}
		var l_gridYTextNode int64 = jm_getFirstChild_0(l_gridYNode)
		_ = l_gridYTextNode
		if (jexc != 0) {
			return 0
		}
		var l_gridY int64 = jm_intValue_0(Integer__new_1(jm_getNodeValue_0(l_gridYTextNode)))
		_ = l_gridY
		if (jexc != 0) {
			return 0
		}
		jm_setGrid_2__hII(this, l_gridX, l_gridY)
		if (jexc != 0) {
			return 0
		}
		var l_enableNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_ENABLED(this), jm_getChildNodes_0(l_gridNode))
		_ = l_enableNode
		if (jexc != 0) {
			return 0
		}
		var l_enableTextNode int64 = jm_getFirstChild_0(l_enableNode)
		_ = l_enableTextNode
		if (jexc != 0) {
			return 0
		}
		jm_showGrid_1__hZ(CanvasDom__uget_grid(this), jm_booleanValue_0(Boolean__new_1(jm_getNodeValue_0(l_enableTextNode))))
		if (jexc != 0) {
			return 0
		}
		var l_possibleNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_POSSIBLE(this), jm_getChildNodes_0(l_gridNode))
		_ = l_possibleNode
		if (jexc != 0) {
			return 0
		}
		var l_possibleTextNode int64 = jm_getFirstChild_0(l_possibleNode)
		_ = l_possibleTextNode
		if (jexc != 0) {
			return 0
		}
		jsetf_isGridPossible(CanvasDom__uget_grid(this), jm_booleanValue_0(Boolean__new_1(jm_getNodeValue_0(l_possibleTextNode))))
		if (jexc != 0) {
			return 0
		}
		var l_graphicItemNodeList int64 = jm_getChildrenWithoutTextNodes_2__hSU(DomHelper__s_getInstance_0(), CanvasDom__uget_GRAPHICITEMS(this), jm_getChildNodes_0(l_canvasNode))
		_ = l_graphicItemNodeList
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_graphicItemNodeList != 0))) {
			CanvasDom__uset_graphicItemHashMap(this, jm_getInstance_1__hO(GraphicItemFactory__s_getInstance_0(), l_graphicItemNodeList))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		jthrow(Exception__new_1(jr_concat(jr_literal(&jls_04baa304e444, "Frame Element Not Found but Found: "), l_name)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func CanvasDom__new_1(p_canvasNode int64) int64 {
	CanvasDom__clinit()
	var this int64 = jnew(jcid_CanvasDom, jsize_CanvasDom)
	_ = this
	CanvasDom__init_1(this, p_canvasNode)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CanvasDom__init_b_1(this int64, p_canvasJPanel int64) int64 {
	var l_canvasJPanel int64 = p_canvasJPanel
	_ = l_canvasJPanel
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CanvasDom__initFields(this)
	CanvasDom__uset_angle(this, jm_getAngle_0(l_canvasJPanel))
	if (jexc != 0) {
		return 0
	}
	CanvasDom__uset_graphicItemHashMap(this, jm_getGraphicItemHashMap_0(l_canvasJPanel))
	if (jexc != 0) {
		return 0
	}
	CanvasDom__uset_dimension(this, jm_getCanvasDimension_0(l_canvasJPanel))
	if (jexc != 0) {
		return 0
	}
	CanvasDom__uset_grid(this, Grid__new_1(jm_getGrid_0(l_canvasJPanel)))
	if (jexc != 0) {
		return 0
	}
	CanvasDom__uset_angle(this, jm_getAngle_0(l_canvasJPanel))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CanvasDom__new_b_1(p_canvasJPanel int64) int64 {
	CanvasDom__clinit()
	var this int64 = jnew(jcid_CanvasDom, jsize_CanvasDom)
	_ = this
	CanvasDom__init_b_1(this, p_canvasJPanel)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CanvasDom__m_getAngle_0(this int64) int64 {
	return CanvasDom__uget_angle(this)
	return 0
	return 0
}
func CanvasDom__m_getGraphicItemHashMap_0(this int64) int64 {
	return CanvasDom__uget_graphicItemHashMap(this)
	return 0
	return 0
}
func CanvasDom__m_setAngle_1__pD(this int64, p_angle int64) int64 {
	var l_angle int64 = p_angle
	_ = l_angle
	CanvasDom__uset_angle(this, l_angle)
	return 0
	return 0
}
func CanvasDom__m_setWorkArea_2__pII(this int64, p_x int64, p_y int64) int64 {
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	jm_setDimension_1__hO(this, IntegerDimension__new_2(l_x, l_y))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CanvasDom__m_setGrid_2__pII(this int64, p_gridX int64, p_gridY int64) int64 {
	var l_gridX int64 = p_gridX
	_ = l_gridX
	var l_gridY int64 = p_gridY
	_ = l_gridY
	jsetf_grid(CanvasDom__uget_grid(this), jm_createXY_2__hII(PointFactory__s_getInstance_0(), l_gridX, l_gridY))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CanvasDom__m_getPointNode_2__pOS(this int64, p_point int64, p_pointName int64) int64 {
	var l_point int64 = p_point
	_ = l_point
	var l_pointName int64 = p_pointName
	_ = l_pointName
	var l_document int64 = WorkAreaJPanel__s_getDocument_0()
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_pointNode int64 = jm_createElement_1__hS(l_document, l_pointName)
	_ = l_pointNode
	if (jexc != 0) {
		return 0
	}
	var l_xNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_X(this))
	_ = l_xNode
	if (jexc != 0) {
		return 0
	}
	var l_xTextNode int64 = jm_createTextNode_1__hS(l_document, jr_strOfLong(jm_getX_0(l_point)))
	_ = l_xTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_xNode, l_xTextNode)
	if (jexc != 0) {
		return 0
	}
	var l_yNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_Y(this))
	_ = l_yNode
	if (jexc != 0) {
		return 0
	}
	var l_yTextNode int64 = jm_createTextNode_1__hS(l_document, jr_strOfLong(jm_getY_0(l_point)))
	_ = l_yTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_yNode, l_yTextNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_pointNode, l_xNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_pointNode, l_yNode)
	if (jexc != 0) {
		return 0
	}
	return l_pointNode
	return 0
	return 0
}
func CanvasDom__m_toDom_0(this int64) int64 {
	var l_document int64 = WorkAreaJPanel__s_getDocument_0()
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_frameNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_FRAME(this))
	_ = l_frameNode
	if (jexc != 0) {
		return 0
	}
	var l_angleNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_ROTATE(this))
	_ = l_angleNode
	if (jexc != 0) {
		return 0
	}
	var l_angleTextNode int64 = jm_createTextNode_1__hS(l_document, jm_toString_0(Double__new_1(jm_getAngle_0(this))))
	_ = l_angleTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_angleNode, l_angleTextNode)
	if (jexc != 0) {
		return 0
	}
	var l_sizeNode int64 = jm_getPointNode_2__hUS(this, jm_createXY_2__hII(PointFactory__s_getInstance_0(), jm_getWidth_0(jm_getDimension_0(this)), jm_getHeight_0(jm_getDimension_0(this))), CanvasDom__uget_SIZE(this))
	_ = l_sizeNode
	if (jexc != 0) {
		return 0
	}
	var l_zoomNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_ZOOM(this))
	_ = l_zoomNode
	if (jexc != 0) {
		return 0
	}
	var l_zoomTextNode int64 = jm_createTextNode_1__hS(l_document, jm_toString_0(Integer__new_1(jm_getZoom_0(jm_getGrid_0(this)))))
	_ = l_zoomTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_zoomNode, l_zoomTextNode)
	if (jexc != 0) {
		return 0
	}
	var l_gridNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_GRID(this))
	_ = l_gridNode
	if (jexc != 0) {
		return 0
	}
	var l_gridSizeNode int64 = jm_getPointNode_2__hUS(this, jgetf_grid(jm_getGrid_0(this)), CanvasDom__uget_SIZE(this))
	_ = l_gridSizeNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_gridNode, l_gridSizeNode)
	if (jexc != 0) {
		return 0
	}
	var l_enableNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_ENABLED(this))
	_ = l_enableNode
	if (jexc != 0) {
		return 0
	}
	var l_enableTextNode int64 = jm_createTextNode_1__hS(l_document, jm_toString_0(Boolean__new_1(jm_isGridOn_0(jm_getGrid_0(this)))))
	_ = l_enableTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_enableNode, l_enableTextNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_gridNode, l_enableNode)
	if (jexc != 0) {
		return 0
	}
	var l_possibleNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_POSSIBLE(this))
	_ = l_possibleNode
	if (jexc != 0) {
		return 0
	}
	var l_possibleTextNode int64 = jm_createTextNode_1__hS(l_document, jm_toString_0(Boolean__new_1(jm_isGridPossible_0(jm_getGrid_0(this)))))
	_ = l_possibleTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_possibleNode, l_possibleTextNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_gridNode, l_possibleNode)
	if (jexc != 0) {
		return 0
	}
	var l_realSizeNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_REAL_SIZE(this))
	_ = l_realSizeNode
	if (jexc != 0) {
		return 0
	}
	var l_vectorCenterGenerator int64 = VectorCenterGenerator__new_0()
	_ = l_vectorCenterGenerator
	if (jexc != 0) {
		return 0
	}
	jm_calculate_1__hO(l_vectorCenterGenerator, jm_getGraphicItemHashMap_0(this))
	if (jexc != 0) {
		return 0
	}
	var l_widthNode int64 = jm_createElement_1__hS(l_document, jgetf_WIDTH(CanvasDom__uget_graphicsStrings(this)))
	_ = l_widthNode
	if (jexc != 0) {
		return 0
	}
	var l_widthTextNode int64 = jm_createTextNode_1__hS(l_document, jr_strOfLong(jm_getWidth_0(l_vectorCenterGenerator)))
	_ = l_widthTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_widthNode, l_widthTextNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_realSizeNode, l_widthNode)
	if (jexc != 0) {
		return 0
	}
	var l_heightNode int64 = jm_createElement_1__hS(l_document, jgetf_HEIGHT(CanvasDom__uget_graphicsStrings(this)))
	_ = l_heightNode
	if (jexc != 0) {
		return 0
	}
	var l_heightTextNode int64 = jm_createTextNode_1__hS(l_document, jr_strOfLong(jm_getHeight_0(l_vectorCenterGenerator)))
	_ = l_heightTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_heightNode, l_heightTextNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_realSizeNode, l_heightNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_frameNode, l_angleNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_frameNode, l_sizeNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_frameNode, l_zoomNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_frameNode, l_gridNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_frameNode, l_realSizeNode)
	if (jexc != 0) {
		return 0
	}
	var l_graphicItemNode int64 = jm_createElement_1__hS(l_document, CanvasDom__uget_GRAPHICITEMS(this))
	_ = l_graphicItemNode
	if (jexc != 0) {
		return 0
	}
	var l_graphicItemArray int64 = jm_toArray_0(jm_keySet_0(jm_getGraphicItemHashMap_0(this)))
	_ = l_graphicItemArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_graphicItemArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N78430 bool = true
		_ = jfirst_N78430
		for {
			if (!jfirst_N78430) {
				l_index = ji((l_index + 1))
			}
			jfirst_N78430 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_item int64 = jm_get_1__hO(CanvasDom__uget_graphicItemHashMap(this), jr_aget(l_graphicItemArray, l_index))
			_ = l_item
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_getName_0(l_item) == LinesGraphicItem__s_getStaticName_0()))) {
				if jt(jm_isValid_0(l_item)) {
					jm_appendChild_1__hU(l_graphicItemNode, jm_toDom_1__hO(l_item, this))
					if (jexc != 0) {
						break
					}
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_frameNode, l_graphicItemNode)
	if (jexc != 0) {
		return 0
	}
	return l_frameNode
	return 0
	return 0
}
func CanvasDom__m_getDimension_0(this int64) int64 {
	return CanvasDom__uget_dimension(this)
	return 0
	return 0
}
func CanvasDom__m_setDimension_1__pO(this int64, p_dimension int64) int64 {
	var l_dimension int64 = p_dimension
	_ = l_dimension
	CanvasDom__uset_dimension(this, l_dimension)
	return 0
	return 0
}
func CanvasDom__m_getGrid_0(this int64) int64 {
	return CanvasDom__uget_grid(this)
	return 0
	return 0
}
var jls_5c75529f608c int64 = 0
var jls_e787499596f6 int64 = 0
var jls_1eb3b08a3470 int64 = 0
var jls_28ad8ec75972 int64 = 0
var jls_0c80fd9a9295 int64 = 0
var jls_815f610abd2b int64 = 0
var jls_8d5a23b07018 int64 = 0
var jls_98914ee14a80 int64 = 0
var jls_12935a0d855e int64 = 0
var jls_a13e1ab9c434 int64 = 0
var jls_c88269f31458 int64 = 0
var jls_04baa304e444 int64 = 0

