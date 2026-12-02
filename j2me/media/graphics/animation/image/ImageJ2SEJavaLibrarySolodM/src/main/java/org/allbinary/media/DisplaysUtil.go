//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.media
// jclass DisplaysUtil extends Object
var DisplaysUtil__sinit int64 = 0
var DisplaysUtil__sv_instance int64 = 0
func DisplaysUtil__sget_instance() int64 {
	DisplaysUtil__clinit()
	return DisplaysUtil__sv_instance
	return 0
}
func DisplaysUtil__sset_instance(v int64) int64 {
	DisplaysUtil__clinit()
	DisplaysUtil__sv_instance = v
	return v
	return 0
}
func DisplaysUtil__clinit() int64 {
	if (DisplaysUtil__sinit != 0) {
		return 0
	}
	DisplaysUtil__sinit = 1
	Object__clinit()
	DisplaysUtil__sv_instance = DisplaysUtil__new_0()
	return 0
	return 0
}
func DisplaysUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func DisplaysUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return DisplaysUtil__initFields(this)
	return 0
}
func DisplaysUtil__new_0() int64 {
	DisplaysUtil__clinit()
	var this int64 = jnew(jcid_DisplaysUtil, jsize_DisplaysUtil)
	_ = this
	DisplaysUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DisplaysUtil__s_getInstance_0() int64 {
	DisplaysUtil__clinit()
	return DisplaysUtil__sget_instance()
	return 0
	return 0
}
func DisplaysUtil__m_getPrimaryScreenSize_0(this int64) int64 {
	var l_dimension int64 = jm_getScreenSize_0(Toolkit__s_getDefaultToolkit_0())
	_ = l_dimension
	if (jexc != 0) {
		return 0
	}
	return Rectangle__new_3(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), jgetf_width(l_dimension), jgetf_height(l_dimension))
	return 0
	return 0
}
func DisplaysUtil__m_getScreenSizesAsRectangleArray_0(this int64) int64 {
	var l_graphicsEnvironment int64 = GraphicsEnvironment__s_getLocalGraphicsEnvironment_0()
	_ = l_graphicsEnvironment
	if (jexc != 0) {
		return 0
	}
	var l_graphicsDeviceArray int64 = jm_getScreenDevices_0(l_graphicsEnvironment)
	_ = l_graphicsDeviceArray
	if (jexc != 0) {
		return 0
	}
	var l_graphicsDevice int64 = 0
	_ = l_graphicsDevice
	var l_displayMode int64 = 0
	_ = l_displayMode
	var l_rectangle int64 = 0
	_ = l_rectangle
	var l_size int64 = jr_alen(l_graphicsDeviceArray)
	_ = l_size
	var l_rectangleArray int64 = jr_newArray(l_size)
	_ = l_rectangleArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N67116 bool = true
		_ = jfirst_N67116
		for {
			if (!jfirst_N67116) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67116 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_graphicsDevice = jr_aget(l_graphicsDeviceArray, l_index)
			if (jexc != 0) {
				break
			}
			l_displayMode = jm_getDisplayMode_0(l_graphicsDevice)
			if (jexc != 0) {
				break
			}
			l_rectangle = Rectangle__new_3(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), jm_getWidth_0(l_displayMode), jm_getHeight_0(l_displayMode))
			if (jexc != 0) {
				break
			}
			jr_aset(l_rectangleArray, l_index, l_rectangle)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_rectangleArray
	return 0
	return 0
}

