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
// jpackage org.allbinary.input.automation
// jclass PointHelper extends Object
var PointHelper__sinit int64 = 0
var PointHelper__sv_two int64 = 0
func PointHelper__sget_two() int64 {
	PointHelper__clinit()
	return PointHelper__sv_two
	return 0
}
func PointHelper__sset_two(v int64) int64 {
	PointHelper__clinit()
	PointHelper__sv_two = v
	return v
	return 0
}
func PointHelper__clinit() int64 {
	if (PointHelper__sinit != 0) {
		return 0
	}
	PointHelper__sinit = 1
	Object__clinit()
	PointHelper__sv_two = jd(2.0)
	return 0
	return 0
}
func PointHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func PointHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PointHelper__initFields(this)
	return 0
	return 0
}
func PointHelper__new_0() int64 {
	PointHelper__clinit()
	var this int64 = jnew(jcid_PointHelper, jsize_PointHelper)
	_ = this
	PointHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PointHelper__s_getCenterPoint_1__pO(p_rectangle int64) int64 {
	PointHelper__clinit()
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	var l_x int64 = jd((jf(jl2d(jm_getX_0(l_rectangle))) + jf(jd((jf(jl2d(jm_getWidth_0(l_rectangle))) / jf(PointHelper__sget_two()))))))
	_ = l_x
	if (jexc != 0) {
		return 0
	}
	var l_y int64 = jd((jf(jl2d(jm_getY_0(l_rectangle))) + jf(jd((jf(jl2d(jm_getHeight_0(l_rectangle))) / jf(PointHelper__sget_two()))))))
	_ = l_y
	if (jexc != 0) {
		return 0
	}
	return PointFactory__s_getInstance_2__hII(jr_d2i(l_x), jr_d2i(l_y))
	return 0
	return 0
}

