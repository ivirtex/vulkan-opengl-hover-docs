[**vkCmdBuildMicromapsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildMicromapsEXT.html) — Build a micromap

To build micromaps represented as a [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) object call:

```c
// Provided by VK_EXT_opacity_micromap
void vkCmdBuildMicromapsEXT(
    VkCommandBuffer commandBuffer,
    uint32_t infoCount,
    const VkMicromapBuildInfoEXT* pInfos);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `infoCount` is the number of micromaps to build. It specifies the number of the `pInfos` structures that **must** be provided.
- `pInfos` is a pointer to an array of `infoCount` [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html) structures defining the data used to build each micromap.

## Description

The `vkCmdBuildMicromapsEXT` command provides the ability to initiate multiple micromap builds, however there is no ordering or synchronization implied between any of the individual micromap builds.

> This means that there **cannot** be any memory aliasing between any micromap memories or scratch memories being used by any of the builds.

The input buffers passed to this command will be referenced by the implementation for the duration of the command’s execution on the device. Micromaps **must** be fully self-contained. The application **can** reuse or free any memory which was used by this command’s execution on the device as an input or as scratch without affecting the results of a subsequent acceleration structure build using the micromap or traversal of that acceleration structure, provided proper synchronization is used as described below.

Accesses to the micromap scratch buffers as identified by the [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html)::`scratchData` buffer device addresses **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_2\_MICROMAP\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of ([VK\_ACCESS\_2\_MICROMAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) | [VK\_ACCESS\_2\_MICROMAP\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)). Accesses to [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html)::`dstMicromap` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_2\_MICROMAP\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_2\_MICROMAP\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html).

Accesses to other input buffers as identified by any used values of [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html)::`data` or [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html)::`triangleArray` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_2\_MICROMAP\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_SHADER\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildMicromapsEXT.html#_description)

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

vkCmdBuildMicromapsEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html)
