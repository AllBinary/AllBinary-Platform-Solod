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
// jpackage org.allbinary.game.health
// jclass HealthBarThreedAnimation extends HealthBarAnimation
// jfield HealthBarThreedAnimation rectangle basicColorFactory object3dProcessor
var HealthBarThreedAnimation__sinit int64 = 0
func HealthBarThreedAnimation__clinit() int64 {
	if (HealthBarThreedAnimation__sinit != 0) {
		return 0
	}
	HealthBarThreedAnimation__sinit = 1
	HealthBarAnimation__clinit()
	return 0
	return 0
}
func HealthBarThreedAnimation__initFields(this int64) int64 {
	HealthBarThreedAnimation__uset_basicColorFactory(this, BasicColorFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	HealthBarThreedAnimation__uset_object3dProcessor(this, jm_getInstanceObject3dProcessor_0(Object3dProcessorUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HealthBarThreedAnimation__init_2(this int64, p_layerInterface int64, p_location int64) int64 {
	var l_layerInterface int64 = p_layerInterface
	_ = l_layerInterface
	var l_location int64 = p_location
	_ = l_location
	HealthBarAnimation__init_2(this, l_layerInterface, l_location)
	if (jexc != 0) {
		return 0
	}
	HealthBarThreedAnimation__initFields(this)
	HealthBarThreedAnimation__uset_basicColor(this, jgetf_GREEN(HealthBarThreedAnimation__uget_basicColorFactory(this)))
	HealthBarThreedAnimation__uset_colorP(this, jm_intValue_0(HealthBarThreedAnimation__uget_basicColor(this)))
	if (jexc != 0) {
		return 0
	}
	HealthBarThreedAnimation__uset_rectangle(this, Rectangle__new_5(0, 0, 1, 1, HealthBarThreedAnimation__uget_basicColor(this)))
	if (jexc != 0) {
		return 0
	}
	jm_setDoubleSidedEnabled_1__hZ(HealthBarThreedAnimation__uget_rectangle(this), 1)
	if (jexc != 0) {
		return 0
	}
	jm_setNormalsEnabled_1__hZ(HealthBarThreedAnimation__uget_rectangle(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_setTexturesEnabled_1__hZ(HealthBarThreedAnimation__uget_rectangle(this), 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HealthBarThreedAnimation__new_2(p_layerInterface int64, p_location int64) int64 {
	HealthBarThreedAnimation__clinit()
	var this int64 = jnew(jcid_HealthBarThreedAnimation, jsize_HealthBarThreedAnimation)
	_ = this
	HealthBarThreedAnimation__init_2(this, p_layerInterface, p_location)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HealthBarThreedAnimation__m_updateColor_0(this int64) int64 {
	var l_colorBufferList int64 = jm_getColor4BufferList_0(jm_getVertices_0(HealthBarThreedAnimation__uget_rectangle(this)))
	_ = l_colorBufferList
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_colorBufferList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = l_size
		_ = l_index
		var jfirst_N73483 bool = true
		_ = jfirst_N73483
		for {
			jfirst_N73483 = false
			if (!jt(jb((jr_predec(&l_index) >= 0)))) {
				break
			}
			jm_set_2__hIU(l_colorBufferList, l_index, HealthBarThreedAnimation__uget_basicColor(this))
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
func HealthBarThreedAnimation__m_updateSize_0(this int64) int64 {
	var l_number3dBufferList int64 = jm_getPointsOnFacesNumber3dBufferList_0(jm_getVertices_0(HealthBarThreedAnimation__uget_rectangle(this)))
	_ = l_number3dBufferList
	if (jexc != 0) {
		return 0
	}
	var l_width int64 = HealthBarThreedAnimation__uget_x2(this)
	_ = l_width
	var l_height int64 = ji((HealthBarThreedAnimation__uget_thickness(this) * 2))
	_ = l_height
	var l_segsH int64 = 1
	_ = l_segsH
	var l_segsW int64 = 1
	_ = l_segsW
	var l_row int64 = 0
	_ = l_row
	var l_col int64 = 0
	_ = l_col
	var l_w int64 = jd2f(jl2d(jidiv(l_width, l_segsW)))
	_ = l_w
	var l_h int64 = jd2f(jl2d(jidiv(l_height, l_segsH)))
	_ = l_h
	var l_width5 int64 = jd2f(jd((jf(jd2f(jl2d(l_width))) / jf(jd(2.0)))))
	_ = l_width5
	var l_height5 int64 = jd2f(jd((jf(jd2f(jl2d(l_height))) / jf(jd(2.0)))))
	_ = l_height5
	var l_index int64 = 0
	_ = l_index
	{
		l_row = 0
		var jfirst_N74046 bool = true
		_ = jfirst_N74046
		for {
			if (!jfirst_N74046) {
				l_row = ji((l_row + 1))
			}
			jfirst_N74046 = false
			if (!jt(jb((l_row <= l_segsH)))) {
				break
			}
			{
				l_col = 0
				var jfirst_N74054 bool = true
				_ = jfirst_N74054
				for {
					if (!jfirst_N74054) {
						l_col = ji((l_col + 1))
					}
					jfirst_N74054 = false
					if (!jt(jb((l_col <= l_segsW)))) {
						break
					}
					jm_set_4__hIDDD(l_number3dBufferList, jr_postinc(&l_index), jd2f(jd((jf(jd2f(jd((jf(jd2f(jl2d(l_col))) * jf(l_w))))) - jf(l_width5)))), jd2f(jd((jf(jd2f(jd((jf(jd2f(jl2d(l_row))) * jf(l_h))))) - jf(l_height5)))), jd(0.0))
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
	return 0
	return 0
}
func HealthBarThreedAnimation__m_onHealthChange_1__pI(this int64, p_newX2 int64) int64 {
	var l_newX2 int64 = p_newX2
	_ = l_newX2
	HealthBarAnimation__m_onHealthChange_1__hI(this, l_newX2)
	if (jexc != 0) {
		return 0
	}
	jm_updateColor_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_updateSize_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HealthBarThreedAnimation__m_paintThreedXYZ_4__pOIII(this int64, p_graphics int64, p_x int64, p_y int64, p_z int64) int64 {
	var l_graphics int64 = p_graphics
	_ = l_graphics
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	var l_z int64 = p_z
	_ = l_z
	var l_openGLESGraphics int64 = l_graphics
	_ = l_openGLESGraphics
	var l_gl int64 = jm_getGl10_0(l_openGLESGraphics)
	_ = l_gl
	if (jexc != 0) {
		return 0
	}
	var l_viewPosition int64 = jm_getViewPosition_0(HealthBarThreedAnimation__uget_allbinaryLayer(this))
	_ = l_viewPosition
	if (jexc != 0) {
		return 0
	}
	var l_positionNumber3d int64 = jm_getPosition_0(HealthBarThreedAnimation__uget_rectangle(this))
	_ = l_positionNumber3d
	if (jexc != 0) {
		return 0
	}
	jsetf_x(l_positionNumber3d, jd((0.0 - jf((jd2f(jl2d(jm_getX_0(l_viewPosition))))))))
	if (jexc != 0) {
		return 0
	}
	jsetf_z(l_positionNumber3d, jd((0.0 - jf((jd2f(jl2d(jm_getY_0(l_viewPosition))))))))
	if (jexc != 0) {
		return 0
	}
	jsetf_y(l_positionNumber3d, jd2f(jl2d(ji((jm_getZ_0(l_viewPosition) + jm_getHeight_0(HealthBarThreedAnimation__uget_allbinaryLayer(this)))))))
	if (jexc != 0) {
		return 0
	}
	jm_drawObject_2__hOO(HealthBarThreedAnimation__uget_object3dProcessor(this), l_gl, HealthBarThreedAnimation__uget_rectangle(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

