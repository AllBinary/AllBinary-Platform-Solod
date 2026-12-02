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
// jpackage org.allbinary.media.image
// jclass ImageJ2SERotationUtil extends Object
// jfield ImageJ2SERotationUtil imageUtil imageJ2SEUtil TWO_PIE
var ImageJ2SERotationUtil__sinit int64 = 0
var ImageJ2SERotationUtil__sv_instance int64 = 0
func ImageJ2SERotationUtil__sget_instance() int64 {
	ImageJ2SERotationUtil__clinit()
	return ImageJ2SERotationUtil__sv_instance
	return 0
}
func ImageJ2SERotationUtil__sset_instance(v int64) int64 {
	ImageJ2SERotationUtil__clinit()
	ImageJ2SERotationUtil__sv_instance = v
	return v
	return 0
}
func ImageJ2SERotationUtil__clinit() int64 {
	if (ImageJ2SERotationUtil__sinit != 0) {
		return 0
	}
	ImageJ2SERotationUtil__sinit = 1
	Object__clinit()
	ImageJ2SERotationUtil__sv_instance = ImageJ2SERotationUtil__new_0()
	return 0
	return 0
}
func ImageJ2SERotationUtil__initFields(this int64) int64 {
	ImageJ2SERotationUtil__uset_imageUtil(this, ImageUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageJ2SERotationUtil__uset_imageJ2SEUtil(this, ImageJ2SEUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageJ2SERotationUtil__uset_TWO_PIE(this, jd((jf(jd(2.0)) * jf(Math__sget_PI()))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageJ2SERotationUtil__s_getInstance_0() int64 {
	ImageJ2SERotationUtil__clinit()
	return ImageJ2SERotationUtil__sget_instance()
	return 0
	return 0
}
func ImageJ2SERotationUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageJ2SERotationUtil__initFields(this)
	return 0
	return 0
}
func ImageJ2SERotationUtil__new_0() int64 {
	ImageJ2SERotationUtil__clinit()
	var this int64 = jnew(jcid_ImageJ2SERotationUtil, jsize_ImageJ2SERotationUtil)
	_ = this
	ImageJ2SERotationUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageJ2SERotationUtil__m_getRotatedImage_2__pOI(this int64, p_bufferedImage int64, p_totalAngle int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	return jm_getRotatedImageRadians_2__hOD(this, l_bufferedImage, jd((jf(jd((jf(ImageJ2SERotationUtil__uget_TWO_PIE(this)) * jf(jl2d(l_totalAngle))))) / jf(jd(360.0)))))
	return 0
	return 0
}
func ImageJ2SERotationUtil__m_getRotatedImageRadians_2__pOD(this int64, p_bufferedImage int64, p_radians int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_radians int64 = p_radians
	_ = l_radians
	var l_newBufferedImage int64 = jm_create_2__hUU(ImageJ2SERotationUtil__uget_imageUtil(this), jm_getWidth_1__hN(l_bufferedImage, 0), jm_getHeight_1__hN(l_bufferedImage, 0))
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	return jm_drawRotatedImageRadians_4__hOOUD(this, l_bufferedImage, l_newBufferedImage, jm_createGraphics_0(l_newBufferedImage), l_radians)
	return 0
	return 0
}
func ImageJ2SERotationUtil__m_drawRotatedImageRadians_4__pOOOD(this int64, p_bufferedImage int64, p_newBufferedImage int64, p_g int64, p_radians int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_newBufferedImage int64 = p_newBufferedImage
	_ = l_newBufferedImage
	var l_g int64 = p_g
	_ = l_g
	var l_radians int64 = p_radians
	_ = l_radians
	jm_rotate_3__hDUU(l_g, l_radians, jidiv(jm_getWidth_1__hN(l_newBufferedImage, 0), 2), jidiv(jm_getHeight_1__hN(l_newBufferedImage, 0), 2))
	if (jexc != 0) {
		return 0
	}
	jm_drawImage_6__hOIIUUN(l_g, l_bufferedImage, 0, 0, jm_getWidth_1__hN(l_bufferedImage, 0), jm_getHeight_1__hN(l_bufferedImage, 0), 0)
	if (jexc != 0) {
		return 0
	}
	jm_dispose_0(l_g)
	if (jexc != 0) {
		return 0
	}
	return l_newBufferedImage
	return 0
	return 0
}
func ImageJ2SERotationUtil__m_rotateImage_3__pOOI(this int64, p_bufferedImage int64, p_newBufferedImage int64, p_totalAngle int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_newBufferedImage int64 = p_newBufferedImage
	_ = l_newBufferedImage
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	var l_g int64 = jm_createGraphics_0(l_newBufferedImage)
	_ = l_g
	if (jexc != 0) {
		return 0
	}
	jm_setBackground_1__hU(l_g, jgetf_TRANSPARENT_COLOR(ImageJ2SERotationUtil__uget_imageJ2SEUtil(this)))
	if (jexc != 0) {
		return 0
	}
	jm_clearRect_4__hIIII(l_g, 0, 0, jm_getWidth_0(l_newBufferedImage), jm_getHeight_0(l_newBufferedImage))
	if (jexc != 0) {
		return 0
	}
	return jm_drawRotatedImageRadians_4__hOOOD(this, l_bufferedImage, l_newBufferedImage, l_g, jd((jf(jd((jf(ImageJ2SERotationUtil__uget_TWO_PIE(this)) * jf(jl2d(l_totalAngle))))) / jf(jd(360.0)))))
	return 0
	return 0
}
func ImageJ2SERotationUtil__m_createRotatedImage_3__pOOI(this int64, p_bufferedImage int64, p_newBufferedImage int64, p_totalAngle int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_newBufferedImage int64 = p_newBufferedImage
	_ = l_newBufferedImage
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	var l_g int64 = jm_createGraphics_0(l_newBufferedImage)
	_ = l_g
	if (jexc != 0) {
		return 0
	}
	return jm_drawRotatedImageRadians_4__hOOOD(this, l_bufferedImage, l_newBufferedImage, l_g, jd((jf(jd((jf(ImageJ2SERotationUtil__uget_TWO_PIE(this)) * jf(jl2d(l_totalAngle))))) / jf(jd(360.0)))))
	return 0
	return 0
}
func ImageJ2SERotationUtil__m_getRotatedImages_3__pOII(this int64, p_bufferedImage int64, p_numberOfFrames int64, p_totalAngle int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_numberOfFrames int64 = p_numberOfFrames
	_ = l_numberOfFrames
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	var l_bufferedImageArray int64 = jr_newArray(l_numberOfFrames)
	_ = l_bufferedImageArray
	if (jexc != 0) {
		return 0
	}
	var l_arc int64 = jd((jf(jd((jf((ImageJ2SERotationUtil__uget_TWO_PIE(this))) * jf(jl2d(l_totalAngle))))) / jf(jd(360.0))))
	_ = l_arc
	var l_size int64 = jr_alen(l_bufferedImageArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72905 bool = true
		_ = jfirst_N72905
		for {
			if (!jfirst_N72905) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72905 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_radians int64 = jd((jf((jd((jf(l_arc) / jf(jl2d(l_size)))))) * jf(jl2d(l_index))))
			_ = l_radians
			jr_aset(l_bufferedImageArray, l_index, jm_getRotatedImageRadians_2__hOD(this, l_bufferedImage, l_radians))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_bufferedImageArray
	return 0
	return 0
}
func ImageJ2SERotationUtil__m_createSpriteImage_1__pA(this int64, p_bufferedImageArray int64) int64 {
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	var l_columns int64 = 9
	_ = l_columns
	var l_rows int64 = 0
	_ = l_rows
	var l_size int64 = jr_alen(l_bufferedImageArray)
	_ = l_size
	if jt(jb((l_size < l_columns))) {
		l_columns = l_size
	}
	l_rows = (jidiv(l_size, l_columns))
	if jt(jb((jirem(l_size, l_columns) != 0))) {
		l_rows = ji((l_rows + 1))
	}
	var l_firstBufferedImage int64 = jr_aget(l_bufferedImageArray, 0)
	_ = l_firstBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImage int64 = jm_create_2__hUU(ImageJ2SERotationUtil__uget_imageUtil(this), ji((jm_getWidth_1__hN(l_firstBufferedImage, 0) * l_columns)), ji((jm_getHeight_1__hN(l_firstBufferedImage, 0) * l_rows)))
	_ = l_bufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_g int64 = jm_createGraphics_0(l_bufferedImage)
	_ = l_g
	if (jexc != 0) {
		return 0
	}
	var l_columnIndex int64 = 0
	_ = l_columnIndex
	var l_rowIndex int64 = 0
	_ = l_rowIndex
	var l_nextBufferedImage int64 = 0
	_ = l_nextBufferedImage
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73792 bool = true
		_ = jfirst_N73792
		for {
			if (!jfirst_N73792) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73792 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			if jt(jb((jt(jb((jidiv(l_index, 9) != 0))) && jt(jb((jirem(l_index, 9) == 0)))))) {
				l_rowIndex = ji((l_rowIndex + 1))
				l_columnIndex = 0
			}
			l_nextBufferedImage = jr_aget(l_bufferedImageArray, l_index)
			if (jexc != 0) {
				break
			}
			jm_drawImage_6__hOUUUUN(l_g, l_nextBufferedImage, ji((jm_getWidth_1__hN(l_nextBufferedImage, 0) * l_columnIndex)), ji((jm_getHeight_1__hN(l_nextBufferedImage, 0) * l_rowIndex)), jm_getWidth_1__hN(l_nextBufferedImage, 0), jm_getHeight_1__hN(l_nextBufferedImage, 0), 0)
			if (jexc != 0) {
				break
			}
			l_columnIndex = ji((l_columnIndex + 1))
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_dispose_0(l_g)
	if (jexc != 0) {
		return 0
	}
	return l_bufferedImage
	return 0
	return 0
}

