[**VkPhysicalDeviceMeshShaderFeaturesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMeshShaderFeaturesNV.html) — Structure describing mesh shading features that can be supported by an implementation

The `VkPhysicalDeviceMeshShaderFeaturesNV` structure is defined as:

```c
// Provided by VK_NV_mesh_shader
typedef struct VkPhysicalDeviceMeshShaderFeaturesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 taskShader;
    VkBool32 meshShader;
} VkPhysicalDeviceMeshShaderFeaturesNV;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `taskShader` specifies whether task shaders are supported. If this feature is not enabled, the [VK\_SHADER\_STAGE\_TASK\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) and [VK\_PIPELINE\_STAGE\_TASK\_SHADER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) enum values **must** not be used.
- `meshShader` specifies whether mesh shaders are supported. If this feature is not enabled, the [VK\_SHADER\_STAGE\_MESH\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) and [VK\_PIPELINE\_STAGE\_MESH\_SHADER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) enum values **must** not be used.

## Description

If the `VkPhysicalDeviceMeshShaderFeaturesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceMeshShaderFeaturesNV`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_NV\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_mesh_shader.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
