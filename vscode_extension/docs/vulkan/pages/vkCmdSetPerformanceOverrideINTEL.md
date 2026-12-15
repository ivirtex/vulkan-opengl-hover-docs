[**vkCmdSetPerformanceOverrideINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPerformanceOverrideINTEL.html) — Performance override settings

Some applications might want to measure the effect of a set of commands with different settings. It is possible to override a particular setting using:

```c
// Provided by VK_INTEL_performance_query
VkResult vkCmdSetPerformanceOverrideINTEL(
    VkCommandBuffer commandBuffer,
    const VkPerformanceOverrideInfoINTEL* pOverrideInfo);
```

## Parameters

- `commandBuffer` is the command buffer where the override takes place.
- `pOverrideInfo` is a pointer to a [VkPerformanceOverrideInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideInfoINTEL.html) structure selecting the parameter to override.

### Valid Usage

- `pOverrideInfo` **must** not be used with a [VkPerformanceOverrideTypeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideTypeINTEL.html) that is not reported available by `vkGetPerformanceParameterINTEL`

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_TRANSFER\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdSetPerformanceOverrideINTEL is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPerformanceOverrideInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideInfoINTEL.html)
