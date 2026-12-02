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
// jclass Grid extends Object
// jfield Grid grid isGridOn isGridPossible zoom isChanged
var Grid__sinit int64 = 0
func Grid__clinit() int64 {
	if (Grid__sinit != 0) {
		return 0
	}
	Grid__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Grid__initFields(this int64) int64 {
	Grid__uset_isGridOn(this, 1)
	if (jexc != 0) {
		return 0
	}
	Grid__uset_isGridPossible(this, 0)
	if (jexc != 0) {
		return 0
	}
	Grid__uset_zoom(this, 3)
	if (jexc != 0) {
		return 0
	}
	Grid__uset_isChanged(this, 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Grid__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Grid__initFields(this)
	return 0
	return 0
}
func Grid__new_0() int64 {
	Grid__clinit()
	var this int64 = jnew(jcid_Grid, jsize_Grid)
	_ = this
	Grid__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Grid__init_1(this int64, p_grid int64) int64 {
	var l_grid int64 = p_grid
	_ = l_grid
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Grid__initFields(this)
	Grid__uset_grid(this, jgetf_grid(l_grid))
	jm_showGrid_1__hU(this, jgetf_isGridOn(l_grid))
	if (jexc != 0) {
		return 0
	}
	Grid__uset_isGridPossible(this, jgetf_isGridPossible(l_grid))
	jm_setZoom_1__hI(this, jm_getZoom_0(l_grid))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Grid__new_1(p_grid int64) int64 {
	Grid__clinit()
	var this int64 = jnew(jcid_Grid, jsize_Grid)
	_ = this
	Grid__init_1(this, p_grid)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Grid__m_isGridOn_0(this int64) int64 {
	return Grid__uget_isGridOn(this)
	return 0
	return 0
}
func Grid__m_isGridPossible_0(this int64) int64 {
	return Grid__uget_isGridPossible(this)
	return 0
	return 0
}
func Grid__m_getGrid_0(this int64) int64 {
	return Grid__uget_grid(this)
	return 0
	return 0
}
func Grid__m_getZoom_0(this int64) int64 {
	return Grid__uget_zoom(this)
	return 0
	return 0
}
func Grid__m_showGrid_1__pZ(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	Grid__uset_isGridOn(this, l_value)
	return 0
	return 0
}
func Grid__m_setZoom_1__pI(this int64, p_zoom int64) int64 {
	var l_zoom int64 = p_zoom
	_ = l_zoom
	Grid__uset_zoom(this, l_zoom)
	if jt(jb((Grid__uget_zoom(this) < 1))) {
		l_zoom = 1
	}
	Grid__uset_isChanged(this, 1)
	return 0
	return 0
}

