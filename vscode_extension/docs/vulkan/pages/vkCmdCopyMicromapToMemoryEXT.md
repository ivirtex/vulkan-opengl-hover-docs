[**vkCmdCopyMicromapToMemoryEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapToMemoryEXT.html) — Copy a micromap to device memory

To copy a [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) to device memory call:

```c
// Provided by VK_EXT_opacity_micromap
void vkCmdCopyMicromapToMemoryEXT(
    VkCommandBuffer commandBuffer,
    const VkCopyMicromapToMemoryInfoEXT* pInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pInfo` is a pointer to a [VkCopyMicromapToMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapToMemoryInfoEXT.html) structure defining the copy operation.

## Description

Accesses to `pInfo->src` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_2\_MICROMAP\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_2\_MICROMAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html). Accesses to the buffer indicated by `pInfo->dst` **must** be synchronized with the [VK\_PIPELINE\_STAGE\_2\_MICROMAP\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage and an access type of [VK\_ACCESS\_TRANSFER\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).

This command produces the same results as [vkCopyMicromapToMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMicromapToMemoryEXT.html), but writes its result to a device address, and is executed on the device rather than the host. The output **may** not necessarily be bit-for-bit identical, but is equally compatible for use with either [vkCmdCopyMemoryToMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToMicromapEXT.html) or [vkCopyMemoryToMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToMicromapEXT.html).

The defined header structure for the serialized data consists of:

- [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) bytes of data matching `VkPhysicalDeviceIDProperties`::`driverUUID`
- [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) bytes of data identifying the compatibility for comparison using [vkGetDeviceMicromapCompatibilityEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceMicromapCompatibilityEXT.html)

The serialized data is written to the buffer (or read from the buffer) according to the host endianness.

### Valid Usage

- `pInfo->dst.deviceAddress` **must** be a valid [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
- `pInfo->dst.deviceAddress` **must** be aligned to `256` bytes
- The `buffer` used to create `pInfo->src` **must** be bound to device memory

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdCopyMicromapToMemoryEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCopyMicromapToMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapToMemoryInfoEXT.html)
