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
// jpackage org.allbinary.media.image.comparison.motion
// jclass ConsolidateMotionRectangles extends MotionRectangles
// jfield ConsolidateMotionRectangles logUtil
var ConsolidateMotionRectangles__sinit int64 = 0
var ConsolidateMotionRectangles__sv_NAME int64 = 0
func ConsolidateMotionRectangles__sget_NAME() int64 {
	ConsolidateMotionRectangles__clinit()
	return ConsolidateMotionRectangles__sv_NAME
	return 0
}
func ConsolidateMotionRectangles__sset_NAME(v int64) int64 {
	ConsolidateMotionRectangles__clinit()
	ConsolidateMotionRectangles__sv_NAME = v
	return v
	return 0
}
func ConsolidateMotionRectangles__clinit() int64 {
	if (ConsolidateMotionRectangles__sinit != 0) {
		return 0
	}
	ConsolidateMotionRectangles__sinit = 1
	MotionRectangles__clinit()
	ConsolidateMotionRectangles__sv_NAME = jr_literal(&jls_94b7351d21a4, "consolidatedMotionRectangles_")
	return 0
	return 0
}
func ConsolidateMotionRectangles__initFields(this int64) int64 {
	ConsolidateMotionRectangles__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ConsolidateMotionRectangles__init_1(this int64, p_motionRectangles int64) int64 {
	var l_motionRectangles int64 = p_motionRectangles
	_ = l_motionRectangles
	MotionRectangles__init_2(this, ConsolidateMotionRectangles__uget_NAME(this), jm_getImageComparisonResult_0(l_motionRectangles))
	if (jexc != 0) {
		return 0
	}
	ConsolidateMotionRectangles__initFields(this)
	var l_vector int64 = jm_getVector_0(l_motionRectangles)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69119 bool = true
		_ = jfirst_N69119
		for {
			if (!jfirst_N69119) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69119 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_motionRectangle int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_motionRectangle
			if (jexc != 0) {
				break
			}
			jm_add_1__hU(l_vector, jm_clone_0(l_motionRectangle))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_consolidateMotionRectangles_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ConsolidateMotionRectangles__new_1(p_motionRectangles int64) int64 {
	ConsolidateMotionRectangles__clinit()
	var this int64 = jnew(jcid_ConsolidateMotionRectangles, jsize_ConsolidateMotionRectangles)
	_ = this
	ConsolidateMotionRectangles__init_1(this, p_motionRectangles)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ConsolidateMotionRectangles__m_consolidateMotionRectangles_0(this int64) int64 {
	var l_vector int64 = jm_getVector_0(this)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(ConsolidateMotionRectangles__uget_logUtil(this), jr_concat(jr_literal(&jls_1cdf0b306fb8, "Start - Size Before: "), jr_strOfLong(jm_size_0(l_vector))), this, jr_literal(&jls_083ac968a716, "consolidateMotionRectangleConstraints"))
	if (jexc != 0) {
		return 0
	}
	var l_removeVector int64 = BasicArrayListD__new_0()
	_ = l_removeVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69561 bool = true
		_ = jfirst_N69561
		for {
			if (!jfirst_N69561) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69561 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_motionRectangle int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_motionRectangle
			if (jexc != 0) {
				break
			}
			{
				var l_i int64 = ji((l_index + 1))
				_ = l_i
				var jfirst_N69635 bool = true
				_ = jfirst_N69635
				for {
					if (!jfirst_N69635) {
						l_i = ji((l_i + 1))
					}
					jfirst_N69635 = false
					if (!jt(jb((l_i < jm_size_0(l_vector))))) {
						break
					}
					var l_motionRectangle2 int64 = jm_get_1__hI(l_vector, l_i)
					_ = l_motionRectangle2
					if (jexc != 0) {
						break
					}
					var l_rectangle int64 = jm_getRectangle_0(l_motionRectangle)
					_ = l_rectangle
					if (jexc != 0) {
						break
					}
					var l_rectangle2 int64 = jm_getRectangle_0(l_motionRectangle2)
					_ = l_rectangle2
					if (jexc != 0) {
						break
					}
					var l_x2 int64 = ji((jgetf_x(l_rectangle) + jgetf_width(l_rectangle)))
					_ = l_x2
					var l_y2 int64 = ji((jgetf_y(l_rectangle) + jgetf_height(l_rectangle)))
					_ = l_y2
					var l_rightX int64 = ji((jgetf_x(l_rectangle2) + jgetf_width(l_rectangle2)))
					_ = l_rightX
					var l_bottomY int64 = ji((jgetf_y(l_rectangle2) + jgetf_height(l_rectangle2)))
					_ = l_bottomY
					if jt(jb((jt(jb((jt(jb((jt(jb((jgetf_x(l_rectangle) <= jgetf_x(l_rectangle2)))) && jt(jb((jgetf_y(l_rectangle) <= jgetf_y(l_rectangle2))))))) && jt(jb((l_x2 >= l_rightX)))))) && jt(jb((l_y2 >= l_bottomY)))))) {
						jm_add_1__hO(l_removeVector, l_motionRectangle2)
						if (jexc != 0) {
							break
						}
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
	jm_remove_1__hO(this, l_removeVector)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ConsolidateMotionRectangles__m_remove_1__pO(this int64, p_removeVector int64) int64 {
	var l_removeVector int64 = p_removeVector
	_ = l_removeVector
	var l_vector int64 = jm_getVector_0(this)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_removeVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70515 bool = true
		_ = jfirst_N70515
		for {
			if (!jfirst_N70515) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70515 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			jm_remove_1__hU(l_vector, jm_get_1__hI(l_removeVector, l_index))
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
var jls_94b7351d21a4 int64 = 0
var jls_1cdf0b306fb8 int64 = 0
var jls_083ac968a716 int64 = 0

