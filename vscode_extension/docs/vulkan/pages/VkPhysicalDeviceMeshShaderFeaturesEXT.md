[**VkPhysicalDeviceMeshShaderFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMeshShaderFeaturesEXT.html) — Structure describing mesh shading features that can be supported by an implementation

The `VkPhysicalDeviceMeshShaderFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_mesh_shader
typedef struct VkPhysicalDeviceMeshShaderFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 taskShader;
    VkBool32 meshShader;
    VkBool32 multiviewMeshShader;
    VkBool32 primitiveFragmentShadingRateMeshShader;
    VkBool32 meshShaderQueries;
} VkPhysicalDeviceMeshShaderFeaturesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `taskShader` specifies whether task shaders are supported. If this feature is not enabled, the [VK\_SHADER\_STAGE\_TASK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) and [VK\_PIPELINE\_STAGE\_TASK\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) enum values **must** not be used.
- `meshShader` specifies whether mesh shaders are supported. If this feature is not enabled, the [VK\_SHADER\_STAGE\_MESH\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) and [VK\_PIPELINE\_STAGE\_MESH\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) enum values **must** not be used.
- `multiviewMeshShader` specifies whether the implementation supports [`multiview`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-multiview) rendering within a render pass, with mesh shaders. If this feature is not enabled, then a pipeline compiled against a subpass with a non-zero view mask **must** not include a mesh shader.
- `primitiveFragmentShadingRateMeshShader` indicates that the implementation supports the [primitive fragment shading rate](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-fragment-shading-rate-primitive) in mesh shaders.
- `meshShaderQueries` indicates that the implementation supports creating query pools using the [VK\_QUERY\_TYPE\_MESH\_PRIMITIVES\_GENERATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) query type and statistic queries containing the [VK\_QUERY\_PIPELINE\_STATISTIC\_TASK\_SHADER\_INVOCATIONS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlagBits.html) and [VK\_QUERY\_PIPELINE\_STATISTIC\_MESH\_SHADER\_INVOCATIONS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlagBits.html) flags.

## Description

If the `VkPhysicalDeviceMeshShaderFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceMeshShaderFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

The corresponding features of the `VkPhysicalDeviceMeshShaderFeaturesNV` structure **must** match those in `VkPhysicalDeviceMeshShaderFeaturesEXT`.

### Valid Usage

- If `multiviewMeshShader` is enabled then `VkPhysicalDeviceMultiviewFeaturesKHR`::`multiview` **must** also be enabled
- If `primitiveFragmentShadingRateMeshShader` is enabled then `VkPhysicalDeviceFragmentShadingRateFeaturesKHR`::`primitiveFragmentShadingRate` **must** also be enabled

## See Also

[VK\_EXT\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mesh_shader.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
