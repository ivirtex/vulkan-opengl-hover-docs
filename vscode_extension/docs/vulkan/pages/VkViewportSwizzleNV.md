[**VkViewportSwizzleNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportSwizzleNV.html) — Structure specifying a viewport swizzle

The `VkViewportSwizzleNV` structure is defined as:

```c
// Provided by VK_NV_viewport_swizzle
typedef struct VkViewportSwizzleNV {
    VkViewportCoordinateSwizzleNV x;
    VkViewportCoordinateSwizzleNV y;
    VkViewportCoordinateSwizzleNV z;
    VkViewportCoordinateSwizzleNV w;
} VkViewportSwizzleNV;
```

## Members

- `x` is a [VkViewportCoordinateSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportCoordinateSwizzleNV.html) value specifying the swizzle operation to apply to the x component of the primitive.
- `y` is a [VkViewportCoordinateSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportCoordinateSwizzleNV.html) value specifying the swizzle operation to apply to the y component of the primitive.
- `z` is a [VkViewportCoordinateSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportCoordinateSwizzleNV.html) value specifying the swizzle operation to apply to the z component of the primitive.
- `w` is a [VkViewportCoordinateSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportCoordinateSwizzleNV.html) value specifying the swizzle operation to apply to the w component of the primitive.

## See Also

[VK\_NV\_viewport\_swizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_viewport_swizzle.html), [VkPipelineViewportSwizzleStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportSwizzleStateCreateInfoNV.html), [VkViewportCoordinateSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportCoordinateSwizzleNV.html), [vkCmdSetViewportSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetViewportSwizzleNV.html)
