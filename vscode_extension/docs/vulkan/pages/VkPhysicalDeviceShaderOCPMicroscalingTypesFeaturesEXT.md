[**VkPhysicalDeviceShaderOCPMicroscalingTypesFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderOCPMicroscalingTypesFeaturesEXT.html) — Structure describing OCP microscaling types features that can be supported by an implementation

The `VkPhysicalDeviceShaderOCPMicroscalingTypesFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_shader_ocp_microscaling_types
typedef struct VkPhysicalDeviceShaderOCPMicroscalingTypesFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 shaderFloat4;
    VkBool32 shaderFloat6;
    VkBool32 shaderFloat8UnsignedE8M0;
    VkBool32 shaderMXInt8;
} VkPhysicalDeviceShaderOCPMicroscalingTypesFeaturesEXT;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `shaderFloat4` indicates whether the implementation supports shaders with the `Float4EXT` or `BitcastExtractEXT` capabilities.
- `shaderFloat6` indicates whether the implementation supports shaders with the `Float6EXT` or `BitcastExtractEXT` capabilities.
- `shaderFloat8UnsignedE8M0` indicates whether the implementation supports shaders with the `Float8UnsignedE8M0EXT` capability.
- `shaderMXInt8` indicates whether the implementation supports shaders with the `MXInt8EXT` capability.

## Description

If the `VkPhysicalDeviceShaderOCPMicroscalingTypesFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceShaderOCPMicroscalingTypesFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_shader\_ocp\_microscaling\_types](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_ocp_microscaling_types.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
