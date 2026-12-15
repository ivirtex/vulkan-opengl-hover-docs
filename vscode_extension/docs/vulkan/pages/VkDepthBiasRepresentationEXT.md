[**VkDepthBiasRepresentationEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html) — Specify the depth bias representation

Possible values of [VkDepthBiasRepresentationInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationInfoEXT.html)::`depthBiasRepresentation`, specifying the depth bias representation are:

```c
// Provided by VK_EXT_depth_bias_control
typedef enum VkDepthBiasRepresentationEXT {
    VK_DEPTH_BIAS_REPRESENTATION_LEAST_REPRESENTABLE_VALUE_FORMAT_EXT = 0,
    VK_DEPTH_BIAS_REPRESENTATION_LEAST_REPRESENTABLE_VALUE_FORCE_UNORM_EXT = 1,
    VK_DEPTH_BIAS_REPRESENTATION_FLOAT_EXT = 2,
} VkDepthBiasRepresentationEXT;
```

## Description

- [VK\_DEPTH\_BIAS\_REPRESENTATION\_LEAST\_REPRESENTABLE\_VALUE\_FORMAT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html) specifies that the depth bias representation is a factor of the format’s r as described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-depthbias-computation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-depthbias-computation).
- [VK\_DEPTH\_BIAS\_REPRESENTATION\_LEAST\_REPRESENTABLE\_VALUE\_FORCE\_UNORM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html) specifies that the depth bias representation is a factor of a constant r defined by the bit-size or mantissa of the format as described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-depthbias-computation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-depthbias-computation).
- [VK\_DEPTH\_BIAS\_REPRESENTATION\_FLOAT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html) specifies that the depth bias representation is a factor of constant r equal to 1.

## See Also

[VK\_EXT\_depth\_bias\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_bias_control.html), [VkDepthBiasRepresentationInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationInfoEXT.html)
