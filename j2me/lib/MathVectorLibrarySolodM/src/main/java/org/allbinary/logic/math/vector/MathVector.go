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
// jclass MathVector extends Object implements MathVectorInterface
// jfield MathVector magnitudeBasicDecimal direction resultBasicDecimal
var MathVector__sinit int64 = 0
func MathVector__clinit() int64 {
	if (MathVector__sinit != 0) {
		return 0
	}
	MathVector__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MathVector__initFields(this int64) int64 {
	return 0
	return 0
}
func MathVector__init_2(this int64, p_magnitudeBasicDecimal int64, p_direction int64) int64 {
	var l_magnitudeBasicDecimal int64 = p_magnitudeBasicDecimal
	_ = l_magnitudeBasicDecimal
	var l_direction int64 = p_direction
	_ = l_direction
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MathVector__initFields(this)
	MathVector__uset_magnitudeBasicDecimal(this, l_magnitudeBasicDecimal)
	MathVector__uset_direction(this, l_direction)
	return 0
	return 0
}
func MathVector__new_2(p_magnitudeBasicDecimal int64, p_direction int64) int64 {
	MathVector__clinit()
	var this int64 = jnew(jcid_MathVector, jsize_MathVector)
	_ = this
	MathVector__init_2(this, p_magnitudeBasicDecimal, p_direction)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MathVector__m_getMagnitude_0(this int64) int64 {
	return MathVector__uget_magnitudeBasicDecimal(this)
	return 0
	return 0
}
func MathVector__m_getDirection_0(this int64) int64 {
	return MathVector__uget_direction(this)
	return 0
	return 0
}
func MathVector__m_getResult_0(this int64) int64 {
	return MathVector__uget_resultBasicDecimal(this)
	return 0
	return 0
}

