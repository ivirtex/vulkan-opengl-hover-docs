[**VkPhysicalDeviceDepthBiasControlFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDepthBiasControlFeaturesEXT.html) — Structure indicating support for depth bias scaling and representation control

The `VkPhysicalDeviceDepthBiasControlFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_depth_bias_control
typedef struct VkPhysicalDeviceDepthBiasControlFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 depthBiasControl;
    VkBool32 leastRepresentableValueForceUnormRepresentation;
    VkBool32 floatRepresentation;
    VkBool32 depthBiasExact;
} VkPhysicalDeviceDepthBiasControlFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `depthBiasControl` indicates whether the implementation supports the `vkCmdSetDepthBias2EXT` command and the `VkDepthBiasRepresentationInfoEXT` structure.
- `leastRepresentableValueForceUnormRepresentation` indicates whether the implementation supports using the [VK\_DEPTH\_BIAS\_REPRESENTATION\_LEAST\_REPRESENTABLE\_VALUE\_FORCE\_UNORM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html) depth bias representation.
- `floatRepresentation` indicates whether the implementation supports using the [VK\_DEPTH\_BIAS\_REPRESENTATION\_FLOAT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html) depth bias representation.
- `depthBiasExact` indicates whether the implementation supports forcing depth bias to not be scaled to ensure a minimum resolvable difference using `VkDepthBiasRepresentationInfoEXT`::`depthBiasExact`.

## See Also

[VK\_EXT\_depth\_bias\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_bias_control.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
