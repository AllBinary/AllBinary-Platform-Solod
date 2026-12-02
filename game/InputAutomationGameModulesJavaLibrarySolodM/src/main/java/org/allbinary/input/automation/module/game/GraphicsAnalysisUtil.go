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
// jpackage org.allbinary.input.automation.module.game
// jclass GraphicsAnalysisUtil extends Object
var GraphicsAnalysisUtil__sinit int64 = 0
var GraphicsAnalysisUtil__sv_MAX int64 = 0
func GraphicsAnalysisUtil__sget_MAX() int64 {
	GraphicsAnalysisUtil__clinit()
	return GraphicsAnalysisUtil__sv_MAX
	return 0
}
func GraphicsAnalysisUtil__sset_MAX(v int64) int64 {
	GraphicsAnalysisUtil__clinit()
	GraphicsAnalysisUtil__sv_MAX = v
	return v
	return 0
}
func GraphicsAnalysisUtil__clinit() int64 {
	if (GraphicsAnalysisUtil__sinit != 0) {
		return 0
	}
	GraphicsAnalysisUtil__sinit = 1
	Object__clinit()
	GraphicsAnalysisUtil__sv_MAX = 122
	return 0
	return 0
}
func GraphicsAnalysisUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func GraphicsAnalysisUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GraphicsAnalysisUtil__initFields(this)
	return 0
	return 0
}
func GraphicsAnalysisUtil__new_0() int64 {
	GraphicsAnalysisUtil__clinit()
	var this int64 = jnew(jcid_GraphicsAnalysisUtil, jsize_GraphicsAnalysisUtil)
	_ = this
	GraphicsAnalysisUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GraphicsAnalysisUtil__s_getNominator_4__pOOOO(p_bufferedImage int64, p_min_x int64, p_max_x int64, p_y int64) int64 {
	GraphicsAnalysisUtil__clinit()
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_min_x int64 = p_min_x
	_ = l_min_x
	var l_max_x int64 = p_max_x
	_ = l_max_x
	var l_y int64 = p_y
	_ = l_y
	{
		var l_index int64 = jm_intValue_0(l_max_x)
		_ = l_index
		var jfirst_N67176 bool = true
		_ = jfirst_N67176
		for {
			if (!jfirst_N67176) {
				l_index = ji((l_index - 1))
			}
			jfirst_N67176 = false
			if (!jt(jb((l_index > jm_intValue_0(l_min_x))))) {
				break
			}
			var l_colorInteger int64 = Integer__s_valueOf_1__hU(jm_getRGB_2__hII(l_bufferedImage, l_index, jm_intValue_0(l_y)))
			_ = l_colorInteger
			if (jexc != 0) {
				break
			}
			var l_automaticCacheInterface int64 = ColorCacheFactory__s_getInstance_0()
			_ = l_automaticCacheInterface
			if (jexc != 0) {
				break
			}
			var l_colorCacheable int64 = jm_get_1__hO(l_automaticCacheInterface, l_colorInteger)
			_ = l_colorCacheable
			if (jexc != 0) {
				break
			}
			var l_color int64 = jm_getColor_0(l_colorCacheable)
			_ = l_color
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((jt(jb((jm_getRed_0(l_color) < GraphicsAnalysisUtil__sget_MAX()))) && jt(jb((jm_getGreen_0(l_color) < GraphicsAnalysisUtil__sget_MAX())))))) && jt(jb((jm_getBlue_0(l_color) < GraphicsAnalysisUtil__sget_MAX())))))) {
			} else {
				return jl2d(ji((l_index - jm_intValue_0(l_min_x))))
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jd(0.0)
	return 0
	return 0
}

