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
// jclass ImageUtil extends Object
// jfield ImageUtil commonStrings commonSeps IIOIMAGE_POOL_NAME CREATE_BUFFERED_IMAGE
var ImageUtil__sinit int64 = 0
var ImageUtil__sv_instance int64 = 0
func ImageUtil__sget_instance() int64 {
	ImageUtil__clinit()
	return ImageUtil__sv_instance
	return 0
}
func ImageUtil__sset_instance(v int64) int64 {
	ImageUtil__clinit()
	ImageUtil__sv_instance = v
	return v
	return 0
}
func ImageUtil__clinit() int64 {
	if (ImageUtil__sinit != 0) {
		return 0
	}
	ImageUtil__sinit = 1
	Object__clinit()
	ImageUtil__sv_instance = ImageUtil__new_0()
	return 0
	return 0
}
func ImageUtil__initFields(this int64) int64 {
	ImageUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageUtil__uset_commonSeps(this, CommonSeps__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageUtil__uset_IIOIMAGE_POOL_NAME(this, jr_literal(&jls_01df27e73470, "IIOIMAGE_POOL_NAME"))
	if (jexc != 0) {
		return 0
	}
	ImageUtil__uset_CREATE_BUFFERED_IMAGE(this, jr_literal(&jls_1e6c7f7a03b5, "createBufferedImage"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageUtil__s_getInstance_0() int64 {
	ImageUtil__clinit()
	return ImageUtil__sget_instance()
	return 0
	return 0
}
func ImageUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageUtil__initFields(this)
	return 0
	return 0
}
func ImageUtil__new_0() int64 {
	ImageUtil__clinit()
	var this int64 = jnew(jcid_ImageUtil, jsize_ImageUtil)
	_ = this
	ImageUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageUtil__m_getDefaultConfiguration_0(this int64) int64 {
	var l_ge int64 = GraphicsEnvironment__s_getLocalGraphicsEnvironment_0()
	_ = l_ge
	if (jexc != 0) {
		return 0
	}
	var l_gd int64 = jm_getDefaultScreenDevice_0(l_ge)
	_ = l_gd
	if (jexc != 0) {
		return 0
	}
	return jm_getDefaultConfiguration_0(l_gd)
	return 0
	return 0
}
func ImageUtil__m_create_2__pII(this int64, p_width int64, p_height int64) int64 {
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	var l_graphicsConfiguration int64 = jm_getDefaultConfiguration_0(this)
	_ = l_graphicsConfiguration
	if (jexc != 0) {
		return 0
	}
	return jm_createCompatibleImage_3__hIIU(l_graphicsConfiguration, l_width, l_height, Transparency__sget_TRANSLUCENT())
	return 0
	return 0
}
func ImageUtil__m_createBufferedImageForResize_3__pAIZ(this int64, p_bufferedImageArray int64, p_percent int64, p_scale int64) int64 {
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	var l_percent int64 = p_percent
	_ = l_percent
	var l_scale int64 = p_scale
	_ = l_scale
	var l_size int64 = jr_alen(l_bufferedImageArray)
	_ = l_size
	var l_scaledBufferedImageArray int64 = jr_newArray(l_size)
	_ = l_scaledBufferedImageArray
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImage int64 = 0
	_ = l_bufferedImage
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72239 bool = true
		_ = jfirst_N72239
		for {
			if (!jfirst_N72239) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72239 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_bufferedImage = jr_aget(l_bufferedImageArray, l_index)
			if (jexc != 0) {
				break
			}
			var l_newWidth int64 = (jidiv(ji((jm_getWidth_0(l_bufferedImage) * l_percent)), 100))
			_ = l_newWidth
			if (jexc != 0) {
				break
			}
			var l_newHeight int64 = (jidiv(ji((jm_getHeight_0(l_bufferedImage) * l_percent)), 100))
			_ = l_newHeight
			if (jexc != 0) {
				break
			}
			jr_aset(l_scaledBufferedImageArray, l_index, jm_createBufferedImage_4__hOIIZ(this, l_bufferedImage, l_newWidth, l_newHeight, l_scale))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_scaledBufferedImageArray
	return 0
	return 0
}
func ImageUtil__m_createBufferedImage2_3__pADZ(this int64, p_bufferedImageArray int64, p_percent int64, p_scale int64) int64 {
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	var l_percent int64 = p_percent
	_ = l_percent
	var l_scale int64 = p_scale
	_ = l_scale
	var l_size int64 = jr_alen(l_bufferedImageArray)
	_ = l_size
	var l_scaledBufferedImageArray int64 = jr_newArray(l_size)
	_ = l_scaledBufferedImageArray
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImage int64 = 0
	_ = l_bufferedImage
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72854 bool = true
		_ = jfirst_N72854
		for {
			if (!jfirst_N72854) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72854 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_bufferedImage = jr_aget(l_bufferedImageArray, l_index)
			if (jexc != 0) {
				break
			}
			var l_newWidth int64 = jr_d2i((jd2f(jd((jf(jd2f(jl2d(jm_getWidth_0(l_bufferedImage)))) * jf(l_percent))))))
			_ = l_newWidth
			if (jexc != 0) {
				break
			}
			var l_newHeight int64 = jr_d2i((jd2f(jd((jf(jd2f(jl2d(jm_getHeight_0(l_bufferedImage)))) * jf(l_percent))))))
			_ = l_newHeight
			if (jexc != 0) {
				break
			}
			jr_aset(l_scaledBufferedImageArray, l_index, jm_createBufferedImage_4__hOIIZ(this, l_bufferedImage, l_newWidth, l_newHeight, l_scale))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_scaledBufferedImageArray
	return 0
	return 0
}
func ImageUtil__m_createBufferedImage3_4__pAIIZ(this int64, p_bufferedImageArray int64, p_width int64, p_height int64, p_scale int64) int64 {
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	var l_scale int64 = p_scale
	_ = l_scale
	var l_size int64 = jr_alen(l_bufferedImageArray)
	_ = l_size
	var l_scaledBufferedImageArray int64 = jr_newArray(l_size)
	_ = l_scaledBufferedImageArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73424 bool = true
		_ = jfirst_N73424
		for {
			if (!jfirst_N73424) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73424 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			jr_aset(l_scaledBufferedImageArray, l_index, jm_createBufferedImage_4__hOIIZ(this, jr_aget(l_bufferedImageArray, l_index), l_width, l_height, l_scale))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_scaledBufferedImageArray
	return 0
	return 0
}
func ImageUtil__m_createBufferedImageForSave_3__pOII(this int64, p_bufferedImage int64, p_newWidth int64, p_newHeight int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_newWidth int64 = p_newWidth
	_ = l_newWidth
	var l_newHeight int64 = p_newHeight
	_ = l_newHeight
	return jm_createBufferedImage_4__hOIIZ(this, l_bufferedImage, l_newWidth, l_newHeight, 1)
	return 0
	return 0
}
func ImageUtil__m_createBufferedImage_4__pOIIZ(this int64, p_bufferedImage int64, p_newWidth int64, p_newHeight int64, p_scale int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_newWidth int64 = p_newWidth
	_ = l_newWidth
	var l_newHeight int64 = p_newHeight
	_ = l_newHeight
	var l_scale int64 = p_scale
	_ = l_scale
	return jm_createBufferedImageAllowTranslate_5__hOIIZZ(this, l_bufferedImage, l_newWidth, l_newHeight, l_scale, 0)
	return 0
	return 0
}
func ImageUtil__m_createBufferedImageAllowTranslate_5__pOIIZZ(this int64, p_bufferedImage int64, p_newWidth int64, p_newHeight int64, p_scale int64, p_allowTranslate int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_newWidth int64 = p_newWidth
	_ = l_newWidth
	var l_newHeight int64 = p_newHeight
	_ = l_newHeight
	var l_scale int64 = p_scale
	_ = l_scale
	var l_allowTranslate int64 = p_allowTranslate
	_ = l_allowTranslate
	var l_width int64 = jl2d(jm_getWidth_0(l_bufferedImage))
	_ = l_width
	if (jexc != 0) {
		return 0
	}
	var l_height int64 = jl2d(jm_getHeight_0(l_bufferedImage))
	_ = l_height
	if (jexc != 0) {
		return 0
	}
	var l_d_newWidth int64 = jl2d(l_newWidth)
	_ = l_d_newWidth
	var l_d_newHeight int64 = jl2d(l_newHeight)
	_ = l_d_newHeight
	var l_widthRatio int64 = jd((jf(l_d_newWidth) / jf(l_width)))
	_ = l_widthRatio
	var l_heightRatio int64 = jd((jf(l_d_newHeight) / jf(l_height)))
	_ = l_heightRatio
	var l_ratioX int64 = jd(1.0)
	_ = l_ratioX
	var l_ratioY int64 = jd(1.0)
	_ = l_ratioY
	if jt(l_scale) {
		l_ratioX = l_widthRatio
		l_ratioY = l_heightRatio
	}
	var l_affineTransform int64 = AffineTransform__s_getScaleInstance_2__hDD(l_ratioX, l_ratioY)
	_ = l_affineTransform
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jnot(l_scale)) && jt(l_allowTranslate)))) {
		var l_dx int64 = jd((jf((jd((jf(jl2d(l_newWidth)) - jf(l_width))))) / jf(jd(2.0))))
		_ = l_dx
		var l_dy int64 = jd((jf((jd((jf(jl2d(l_newHeight)) - jf(l_height))))) / jf(jd(2.0))))
		_ = l_dy
		jm_translate_2__hDD(l_affineTransform, l_dx, l_dy)
		if (jexc != 0) {
			return 0
		}
	}
	var l_newBufferedImage int64 = BufferedImage__new_3(l_newWidth, l_newHeight, BufferedImage__sget_TYPE_INT_ARGB_PRE())
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_graphics int64 = jm_createGraphics_0(l_newBufferedImage)
	_ = l_graphics
	if (jexc != 0) {
		return 0
	}
	jm_drawRenderedImage_2__hOO(l_graphics, l_bufferedImage, l_affineTransform)
	if (jexc != 0) {
		return 0
	}
	return l_newBufferedImage
	return 0
	return 0
}
func ImageUtil__m_createBufferedImageWithLargerCanvas_3__pOII(this int64, p_bufferedImage int64, p_newWidth int64, p_newHeight int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_newWidth int64 = p_newWidth
	_ = l_newWidth
	var l_newHeight int64 = p_newHeight
	_ = l_newHeight
	var l_width int64 = jl2d(jm_getWidth_0(l_bufferedImage))
	_ = l_width
	if (jexc != 0) {
		return 0
	}
	var l_height int64 = jl2d(jm_getHeight_0(l_bufferedImage))
	_ = l_height
	if (jexc != 0) {
		return 0
	}
	var l_d_newWidth int64 = jl2d(l_newWidth)
	_ = l_d_newWidth
	var l_d_newHeight int64 = jl2d(l_newHeight)
	_ = l_d_newHeight
	var l_widthRatio int64 = jd((jf(l_d_newWidth) / jf(l_width)))
	_ = l_widthRatio
	var l_heightRatio int64 = jd((jf(l_d_newHeight) / jf(l_height)))
	_ = l_heightRatio
	var l_dx2 int64 = jr_d2i((jd((jf(jl2d(l_newWidth)) - jf(l_width)))))
	_ = l_dx2
	var l_dy2 int64 = jr_d2i((jd((jf(jl2d(l_newHeight)) - jf(l_height)))))
	_ = l_dy2
	var l_dx int64 = jidiv(l_dx2, 2)
	_ = l_dx
	var l_dy int64 = jidiv(l_dy2, 2)
	_ = l_dy
	var l_dx4 int64 = jidiv(l_dx2, 4)
	_ = l_dx4
	var l_dy4 int64 = jidiv(l_dy2, 4)
	_ = l_dy4
	var l_newBufferedImage int64 = BufferedImage__new_3(l_newWidth, l_newHeight, BufferedImage__sget_TYPE_INT_ARGB_PRE())
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_graphics int64 = jm_createGraphics_0(l_newBufferedImage)
	_ = l_graphics
	if (jexc != 0) {
		return 0
	}
	jm_drawImage_4__hOIIN(l_graphics, l_bufferedImage, l_dx4, l_dy4, 0)
	if (jexc != 0) {
		return 0
	}
	return l_newBufferedImage
	return 0
	return 0
}
func ImageUtil__m_convertToBufferedImage_1__pO(this int64, p_toolkitImage int64) int64 {
	var l_toolkitImage int64 = p_toolkitImage
	_ = l_toolkitImage
	if jt(jb((l_toolkitImage == 0))) {
		return 0
	}
	var l_bufferedImage int64 = BufferedImage__new_3(jm_getWidth_1__hN(l_toolkitImage, 0), jm_getHeight_1__hN(l_toolkitImage, 0), BufferedImage__sget_TYPE_INT_ARGB())
	_ = l_bufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_g2d int64 = jm_createGraphics_0(l_bufferedImage)
	_ = l_g2d
	if (jexc != 0) {
		return 0
	}
	jm_drawImage_4__hOIIN(l_g2d, l_toolkitImage, 0, 0, 0)
	if (jexc != 0) {
		return 0
	}
	jm_dispose_0(l_g2d)
	if (jexc != 0) {
		return 0
	}
	return l_bufferedImage
	return 0
	return 0
}
func ImageUtil__m_getBufferedImage_1__pO(this int64, p_image int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_bufferedImage int64 = 0
	_ = l_bufferedImage
	if jt(jm_isMutable_0(l_image)) {
		var l_j2seImage int64 = l_image
		_ = l_j2seImage
		l_bufferedImage = jm_getImage_0(l_j2seImage)
		if (jexc != 0) {
			return 0
		}
	} else {
		var l_j2seImage int64 = l_image
		_ = l_j2seImage
		l_bufferedImage = jm_getImage_0(l_j2seImage)
		if (jexc != 0) {
			return 0
		}
	}
	return l_bufferedImage
	return 0
	return 0
}
func ImageUtil__m_toString_1__pO(this int64, p_bufferedImage int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_commonLabels int64 = CommonLabels__s_getInstance_0()
	_ = l_commonLabels
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_21f0204edf79, " BufferedImage -"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_WIDTH_LABEL(l_commonLabels))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getWidth_0(l_bufferedImage))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_HEIGHT_LABEL(l_commonLabels))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getHeight_0(l_bufferedImage))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5f9af21e682a, " Type: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getType_0(l_bufferedImage))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_01df27e73470 int64 = 0
var jls_1e6c7f7a03b5 int64 = 0
var jls_21f0204edf79 int64 = 0
var jls_5f9af21e682a int64 = 0

