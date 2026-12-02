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
// jclass ConstrainedMotionRectangles extends MotionRectangles
// jfield ConstrainedMotionRectangles logUtil motionRectangleConstraintsInterface
var ConstrainedMotionRectangles__sinit int64 = 0
var ConstrainedMotionRectangles__sv_NAME int64 = 0
func ConstrainedMotionRectangles__sget_NAME() int64 {
	ConstrainedMotionRectangles__clinit()
	return ConstrainedMotionRectangles__sv_NAME
	return 0
}
func ConstrainedMotionRectangles__sset_NAME(v int64) int64 {
	ConstrainedMotionRectangles__clinit()
	ConstrainedMotionRectangles__sv_NAME = v
	return v
	return 0
}
func ConstrainedMotionRectangles__clinit() int64 {
	if (ConstrainedMotionRectangles__sinit != 0) {
		return 0
	}
	ConstrainedMotionRectangles__sinit = 1
	MotionRectangles__clinit()
	ConstrainedMotionRectangles__sv_NAME = jr_literal(&jls_498eb162cf6a, "constrainedMotionRectangles_")
	return 0
	return 0
}
func ConstrainedMotionRectangles__initFields(this int64) int64 {
	ConstrainedMotionRectangles__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ConstrainedMotionRectangles__init_2(this int64, p_motionRectangleConstraintsInterface int64, p_motionRectangles int64) int64 {
	var l_motionRectangleConstraintsInterface int64 = p_motionRectangleConstraintsInterface
	_ = l_motionRectangleConstraintsInterface
	var l_motionRectangles int64 = p_motionRectangles
	_ = l_motionRectangles
	MotionRectangles__init_2(this, ConstrainedMotionRectangles__uget_NAME(this), jm_getImageComparisonResult_0(l_motionRectangles))
	if (jexc != 0) {
		return 0
	}
	ConstrainedMotionRectangles__initFields(this)
	jm_setMotionRectangleConstraintsInterface_1__hO(this, l_motionRectangleConstraintsInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ConstrainedMotionRectangles__new_2(p_motionRectangleConstraintsInterface int64, p_motionRectangles int64) int64 {
	ConstrainedMotionRectangles__clinit()
	var this int64 = jnew(jcid_ConstrainedMotionRectangles, jsize_ConstrainedMotionRectangles)
	_ = this
	ConstrainedMotionRectangles__init_2(this, p_motionRectangleConstraintsInterface, p_motionRectangles)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ConstrainedMotionRectangles__m_applyMotionRectangleConstraints_1__pO(this int64, p_motionRectangles int64) int64 {
	var l_motionRectangles int64 = p_motionRectangles
	_ = l_motionRectangles
	jm_putF_3__hSOS(ConstrainedMotionRectangles__uget_logUtil(this), jr_concat(jr_literal(&jls_1cdf0b306fb8, "Start - Size Before: "), jr_strOfLong(jm_size_0(jm_getVector_0(l_motionRectangles)))), this, jr_literal(&jls_6adbd8285fe3, "applyMotionRectangleConstraints"))
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImageArray int64 = jm_getBufferedImages_0(jm_getImageComparisonResult_0(l_motionRectangles))
	_ = l_bufferedImageArray
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImage int64 = jr_aget(l_bufferedImageArray, 1)
	_ = l_bufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_vector2 int64 = jm_getVector_0(l_motionRectangles)
	_ = l_vector2
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector2)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69578 bool = true
		_ = jfirst_N69578
		for {
			if (!jfirst_N69578) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69578 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_motionRectangle int64 = jm_get_1__hI(l_vector2, l_index)
			_ = l_motionRectangle
			if (jexc != 0) {
				break
			}
			var l_rectangle int64 = jm_getRectangle_0(l_motionRectangle)
			_ = l_rectangle
			if (jexc != 0) {
				break
			}
			var l_isTooSmall int64 = jm_isTooSmall_1__hO(jm_getMotionRectangleConstraintsInterface_0(this), l_rectangle)
			_ = l_isTooSmall
			if (jexc != 0) {
				break
			}
			if jt(l_isTooSmall) {
				continue
			}
			var l_isAreaTooSmall int64 = jm_isAreaTooSmall_1__hO(jm_getMotionRectangleConstraintsInterface_0(this), l_rectangle)
			_ = l_isAreaTooSmall
			if (jexc != 0) {
				break
			}
			if jt(l_isAreaTooSmall) {
				continue
			}
			var l_isTooBig int64 = jm_isTooBig_1__hO(jm_getMotionRectangleConstraintsInterface_0(this), l_rectangle)
			_ = l_isTooBig
			if (jexc != 0) {
				break
			}
			if jt(l_isTooBig) {
				continue
			}
			var l_isValid int64 = jm_isValid_3__hUOU(jm_getMotionRectangleConstraintsInterface_0(this), jm_getFrameTwo_0(jm_getImageComparisonResult_0(this)), l_bufferedImage, jm_getRectangle_0(l_motionRectangle))
			_ = l_isValid
			if (jexc != 0) {
				break
			}
			if jt(jnot(l_isValid)) {
				continue
			}
			if jt(jb((jt(jb((jt(jb((jt(jnot(l_isTooSmall)) && jt(jnot(l_isAreaTooSmall))))) && jt(jnot(l_isTooBig))))) && jt(l_isValid)))) {
				jm_add_1__hO(l_vector, l_motionRectangle)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_setVector_1__hO(this, l_vector)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ConstrainedMotionRectangles__m_getMotionRectangleConstraintsInterface_0(this int64) int64 {
	return ConstrainedMotionRectangles__uget_motionRectangleConstraintsInterface(this)
	return 0
	return 0
}
func ConstrainedMotionRectangles__m_setMotionRectangleConstraintsInterface_1__pO(this int64, p_motionRectangleConstraintsInterface int64) int64 {
	var l_motionRectangleConstraintsInterface int64 = p_motionRectangleConstraintsInterface
	_ = l_motionRectangleConstraintsInterface
	ConstrainedMotionRectangles__uset_motionRectangleConstraintsInterface(this, l_motionRectangleConstraintsInterface)
	return 0
	return 0
}
var jls_498eb162cf6a int64 = 0
var jls_1cdf0b306fb8 int64 = 0
var jls_6adbd8285fe3 int64 = 0

