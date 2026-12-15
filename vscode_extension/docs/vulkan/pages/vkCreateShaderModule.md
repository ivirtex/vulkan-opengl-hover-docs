[**vkCreateShaderModule**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShaderModule.html) — Creates a new shader module object

To create a shader module, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkCreateShaderModule(
    VkDevice device,
    const VkShaderModuleCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkShaderModule* pShaderModule);
```

## Parameters

- `device` is the logical device that creates the shader module.
- `pCreateInfo` is a pointer to a [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structure.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pShaderModule` is a pointer to a [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html) handle in which the resulting shader module object is returned.

## Description

Once a shader module has been created, any entry points it contains **can** be used in pipeline shader stages as described in [Compute Pipelines](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-compute) and [Graphics Pipelines](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics) .

> If the [`maintenance5`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance5) feature is enabled, shader module creation can be omitted entirely. Instead, applications should provide the [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structure directly in to pipeline creation by chaining it to [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html). This avoids the overhead of creating and managing an additional object.

### Valid Usage

- If `pCreateInfo` is not `NULL`, `pCreateInfo->pNext` **must** be `NULL` or a pointer to a valid instance of

  - [VkShaderModuleValidationCacheCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleValidationCacheCreateInfoEXT.html)
  - [VkValidationFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeaturesEXT.html)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_SHADER_NV`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html), [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html)
