[**VkColorBlendAdvancedEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorBlendAdvancedEXT.html) — Structure specifying the advanced blend operation parameters for an attachment

The `VkColorBlendAdvancedEXT` structure is defined as:

```c
// Provided by VK_EXT_extended_dynamic_state3, VK_EXT_shader_object
typedef struct VkColorBlendAdvancedEXT {
    VkBlendOp advancedBlendOp;
    VkBool32 srcPremultiplied;
    VkBool32 dstPremultiplied;
    VkBlendOverlapEXT blendOverlap;
    VkBool32 clampResults;
} VkColorBlendAdvancedEXT;
```

## Members

- `advancedBlendOp` selects which blend operation is used to calculate the RGB values to write to the color attachment.
- `srcPremultiplied` specifies whether the source color of the blend operation is treated as premultiplied.
- `dstPremultiplied` specifies whether the destination color of the blend operation is treated as premultiplied.
- `blendOverlap` is a [VkBlendOverlapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html) value specifying how the source and destination sample’s coverage is correlated.
- `clampResults` specifies that results **must** be clamped to the \[0,1] range before writing to the attachment, which is useful when the attachment format is not normalized fixed-point.

### Valid Usage

- `advancedBlendOp` **must** be an [advanced blend operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-blend-advanced)
- If the [non-premultiplied source color](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-advancedBlendNonPremultipliedSrcColor) property is not supported, `srcPremultiplied` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- If the [non-premultiplied destination color](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-advancedBlendNonPremultipliedDstColor) property is not supported, `dstPremultiplied` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- If the [correlated overlap](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-advancedBlendCorrelatedOverlap) property is not supported, `blendOverlap` **must** be [VK\_BLEND\_OVERLAP\_UNCORRELATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html)

## See Also

[VK\_EXT\_extended\_dynamic\_state3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state3.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkBlendOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html), [VkBlendOverlapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [vkCmdSetColorBlendAdvancedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetColorBlendAdvancedEXT.html)
