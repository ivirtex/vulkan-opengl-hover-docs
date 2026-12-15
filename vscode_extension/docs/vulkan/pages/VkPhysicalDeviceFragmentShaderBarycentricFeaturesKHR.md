[**VkPhysicalDeviceFragmentShaderBarycentricFeaturesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentShaderBarycentricFeaturesKHR.html) — Structure describing barycentric support in fragment shaders that can be supported by an implementation

The `VkPhysicalDeviceFragmentShaderBarycentricFeaturesKHR` structure is defined as:

```c
// Provided by VK_KHR_fragment_shader_barycentric
typedef struct VkPhysicalDeviceFragmentShaderBarycentricFeaturesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 fragmentShaderBarycentric;
} VkPhysicalDeviceFragmentShaderBarycentricFeaturesKHR;
```

```c
// Provided by VK_NV_fragment_shader_barycentric
// Equivalent to VkPhysicalDeviceFragmentShaderBarycentricFeaturesKHR
typedef VkPhysicalDeviceFragmentShaderBarycentricFeaturesKHR VkPhysicalDeviceFragmentShaderBarycentricFeaturesNV;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `fragmentShaderBarycentric` indicates that the implementation supports the `BaryCoordKHR` and `BaryCoordNoPerspKHR` SPIR-V fragment shader built-ins and supports the `PerVertexKHR` SPIR-V decoration on fragment shader input variables.

## Description

See [Barycentric Interpolation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-barycentric) for more information.

If the `VkPhysicalDeviceFragmentShaderBarycentricFeaturesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceFragmentShaderBarycentricFeaturesKHR`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_KHR\_fragment\_shader\_barycentric](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_fragment_shader_barycentric.html), [VK\_NV\_fragment\_shader\_barycentric](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_fragment_shader_barycentric.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
