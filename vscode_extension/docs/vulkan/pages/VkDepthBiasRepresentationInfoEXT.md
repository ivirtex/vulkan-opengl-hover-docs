[**VkDepthBiasRepresentationInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationInfoEXT.html) — Structure specifying depth bias parameters

The `VkDepthBiasRepresentationInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_depth_bias_control
typedef struct VkDepthBiasRepresentationInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDepthBiasRepresentationEXT depthBiasRepresentation;
    VkBool32 depthBiasExact;
} VkDepthBiasRepresentationInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `depthBiasRepresentation` is a [VkDepthBiasRepresentationEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html) value specifying the depth bias representation.
- `depthBiasExact` specifies that the implementation is not allowed to scale the depth bias value to ensure a minimum resolvable distance.

### Valid Usage

- If the [`leastRepresentableValueForceUnormRepresentation`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-leastRepresentableValueForceUnormRepresentation) feature is not enabled, `depthBiasRepresentation` **must** not be [VK\_DEPTH\_BIAS\_REPRESENTATION\_LEAST\_REPRESENTABLE\_VALUE\_FORCE\_UNORM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html)
- If the [`floatRepresentation`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-floatRepresentation) feature is not enabled, `depthBiasRepresentation` **must** not be [VK\_DEPTH\_BIAS\_REPRESENTATION\_FLOAT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html)
- If the [`depthBiasExact`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-depthBiasExact) feature is not enabled, `depthBiasExact` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)

## See Also

[VK\_EXT\_depth\_bias\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_bias_control.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDepthBiasRepresentationEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
