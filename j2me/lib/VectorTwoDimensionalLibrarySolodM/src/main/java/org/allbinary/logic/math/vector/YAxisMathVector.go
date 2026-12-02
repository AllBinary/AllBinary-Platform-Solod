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
// jpackage org.allbinary.logic.math.vector
// jclass YAxisMathVector extends MathVector
var YAxisMathVector__sinit int64 = 0
func YAxisMathVector__clinit() int64 {
	if (YAxisMathVector__sinit != 0) {
		return 0
	}
	YAxisMathVector__sinit = 1
	MathVector__clinit()
	return 0
	return 0
}
func YAxisMathVector__initFields(this int64) int64 {
	return 0
	return 0
}
func YAxisMathVector__init_2(this int64, p_magnitudeBasicDecimal int64, p_direction int64) int64 {
	var l_magnitudeBasicDecimal int64 = p_magnitudeBasicDecimal
	_ = l_magnitudeBasicDecimal
	var l_direction int64 = p_direction
	_ = l_direction
	MathVector__init_2(this, l_magnitudeBasicDecimal, l_direction)
	if (jexc != 0) {
		return 0
	}
	YAxisMathVector__initFields(this)
	jm_calculate_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func YAxisMathVector__new_2(p_magnitudeBasicDecimal int64, p_direction int64) int64 {
	YAxisMathVector__clinit()
	var this int64 = jnew(jcid_YAxisMathVector, jsize_YAxisMathVector)
	_ = this
	YAxisMathVector__init_2(this, p_magnitudeBasicDecimal, p_direction)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func YAxisMathVector__m_getResult_0(this int64) int64 {
	return YAxisMathVector__uget_resultBasicDecimal(this)
	return 0
	return 0
}
func YAxisMathVector__m_calculate_0(this int64) int64 {
	var l_result int64 = YAxisMathVectorUtil__s_calculate_2__hLI(jm_getUnscaled_0(jm_getMagnitude_0(this)), jm_getDirection_0(this))
	_ = l_result
	if (jexc != 0) {
		return 0
	}
	YAxisMathVector__uset_resultBasicDecimal(this, BasicDecimal__new_1(l_result))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

