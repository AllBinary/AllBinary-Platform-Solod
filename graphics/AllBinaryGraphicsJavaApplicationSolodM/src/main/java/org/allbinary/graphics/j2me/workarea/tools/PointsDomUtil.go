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
// jclass PointsDomUtil extends Object
// jfield PointsDomUtil LINES POINTONE POINTTWO ROTATEDPOINTONE ROTATEDPOINTTWO LINE
var PointsDomUtil__sinit int64 = 0
var PointsDomUtil__sv_instance int64 = 0
func PointsDomUtil__sget_instance() int64 {
	PointsDomUtil__clinit()
	return PointsDomUtil__sv_instance
	return 0
}
func PointsDomUtil__sset_instance(v int64) int64 {
	PointsDomUtil__clinit()
	PointsDomUtil__sv_instance = v
	return v
	return 0
}
func PointsDomUtil__clinit() int64 {
	if (PointsDomUtil__sinit != 0) {
		return 0
	}
	PointsDomUtil__sinit = 1
	Object__clinit()
	PointsDomUtil__sv_instance = PointsDomUtil__new_0()
	return 0
	return 0
}
func PointsDomUtil__initFields(this int64) int64 {
	PointsDomUtil__uset_LINES(this, jr_literal(&jls_75abe84faa3a, "lines"))
	if (jexc != 0) {
		return 0
	}
	PointsDomUtil__uset_POINTONE(this, jr_literal(&jls_85e0ae964482, "pointOne"))
	if (jexc != 0) {
		return 0
	}
	PointsDomUtil__uset_POINTTWO(this, jr_literal(&jls_279131677d69, "pointTwo"))
	if (jexc != 0) {
		return 0
	}
	PointsDomUtil__uset_ROTATEDPOINTONE(this, jr_literal(&jls_0c81516c6893, "rotatedPointOne"))
	if (jexc != 0) {
		return 0
	}
	PointsDomUtil__uset_ROTATEDPOINTTWO(this, jr_literal(&jls_52e5dc2b43e7, "rotatedPointTwo"))
	if (jexc != 0) {
		return 0
	}
	PointsDomUtil__uset_LINE(this, jr_literal(&jls_1e1880cb00e9, "line"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PointsDomUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return PointsDomUtil__initFields(this)
	return 0
}
func PointsDomUtil__new_0() int64 {
	PointsDomUtil__clinit()
	var this int64 = jnew(jcid_PointsDomUtil, jsize_PointsDomUtil)
	_ = this
	PointsDomUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PointsDomUtil__s_getInstance_0() int64 {
	PointsDomUtil__clinit()
	return PointsDomUtil__sget_instance()
	return 0
	return 0
}
func PointsDomUtil__m_toDom_2__pOO(this int64, p_canvasDom int64, p_pointVector int64) int64 {
	var l_canvasDom int64 = p_canvasDom
	_ = l_canvasDom
	var l_pointVector int64 = p_pointVector
	_ = l_pointVector
	var l_tempPointVector int64 = jm_doTransforms_3__hOOU(PointsUtil__s_getInstance_0(), l_pointVector, Double__new_1(jm_getAngle_0(l_canvasDom)), jm_createXY_2__hUU(PointFactory__s_getInstance_0(), jm_getWidth_0(jm_getDimension_0(l_canvasDom)), jm_getHeight_0(jm_getDimension_0(l_canvasDom))))
	_ = l_tempPointVector
	if (jexc != 0) {
		return 0
	}
	var l_document int64 = WorkAreaJPanel__s_getDocument_0()
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_linesNode int64 = jm_createElement_1__hS(l_document, PointsDomUtil__uget_LINES(this))
	_ = l_linesNode
	if (jexc != 0) {
		return 0
	}
	var l_size2 int64 = jm_size_0(l_tempPointVector)
	_ = l_size2
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_pointVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_firstPoint int64 = 0
	_ = l_firstPoint
	var l_rotatedFirstPoint int64 = 0
	_ = l_rotatedFirstPoint
	var l_index int64 = 0
	_ = l_index
	if jt(jb((jt(jb((l_index < l_size))) && jt(jb((l_index < l_size2)))))) {
		l_rotatedFirstPoint = jm_get_1__hI(l_tempPointVector, l_index)
		if (jexc != 0) {
			return 0
		}
		l_firstPoint = jm_get_1__hI(l_pointVector, l_index)
		if (jexc != 0) {
			return 0
		}
		l_index = ji((l_index + 1))
	}
	for jt(jb((jt(jb((l_index < l_size))) && jt(jb((l_index < l_size2)))))) {
		var l_lineNode int64 = jm_createElement_1__hS(l_document, PointsDomUtil__uget_LINE(this))
		_ = l_lineNode
		if (jexc != 0) {
			break
		}
		var l_rotatedSecondPoint int64 = jm_get_1__hI(l_tempPointVector, l_index)
		_ = l_rotatedSecondPoint
		if (jexc != 0) {
			break
		}
		var l_secondPoint int64 = jm_get_1__hI(l_pointVector, l_index)
		_ = l_secondPoint
		if (jexc != 0) {
			break
		}
		var l_pointOneNode int64 = jm_getPointNode_2__hOS(this, l_firstPoint, PointsDomUtil__uget_POINTONE(this))
		_ = l_pointOneNode
		if (jexc != 0) {
			break
		}
		var l_pointTwoNode int64 = jm_getPointNode_2__hOS(this, l_secondPoint, PointsDomUtil__uget_POINTTWO(this))
		_ = l_pointTwoNode
		if (jexc != 0) {
			break
		}
		var l_rotatedPointOneNode int64 = jm_getPointNode_2__hOS(this, l_rotatedFirstPoint, PointsDomUtil__uget_ROTATEDPOINTONE(this))
		_ = l_rotatedPointOneNode
		if (jexc != 0) {
			break
		}
		var l_rotatedPointTwoNode int64 = jm_getPointNode_2__hOS(this, l_rotatedSecondPoint, PointsDomUtil__uget_ROTATEDPOINTTWO(this))
		_ = l_rotatedPointTwoNode
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_lineNode, l_pointOneNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_lineNode, l_pointTwoNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_lineNode, l_rotatedPointOneNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_lineNode, l_rotatedPointTwoNode)
		if (jexc != 0) {
			break
		}
		l_firstPoint = l_secondPoint
		l_rotatedFirstPoint = l_rotatedSecondPoint
		jm_appendChild_1__hO(l_linesNode, l_lineNode)
		if (jexc != 0) {
			break
		}
		l_index = ji((l_index + 1))
	}
	if (jexc != 0) {
		return 0
	}
	return l_linesNode
	return 0
	return 0
}
func PointsDomUtil__m_getPointNode_2__pOS(this int64, p_point int64, p_pointName int64) int64 {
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
	var l_xNode int64 = jm_createElement_1__hS(l_document, jgetf_X(PositionStrings__s_getInstance_0()))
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
	var l_yNode int64 = jm_createElement_1__hS(l_document, jgetf_Y(PositionStrings__s_getInstance_0()))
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
var jls_75abe84faa3a int64 = 0
var jls_85e0ae964482 int64 = 0
var jls_279131677d69 int64 = 0
var jls_0c81516c6893 int64 = 0
var jls_52e5dc2b43e7 int64 = 0
var jls_1e1880cb00e9 int64 = 0

