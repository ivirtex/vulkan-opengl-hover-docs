[**VkSubmitInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html) — Structure specifying a queue submit operation

The `VkSubmitInfo` structure is defined as:

> This functionality is superseded by [VkSubmitInfo2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VkSubmitInfo2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#deprecation-sync2) for more information.

```c
// Provided by VK_VERSION_1_0
typedef struct VkSubmitInfo {
    VkStructureType                sType;
    const void*                    pNext;
    uint32_t                       waitSemaphoreCount;
    const VkSemaphore*             pWaitSemaphores;
    const VkPipelineStageFlags*    pWaitDstStageMask;
    uint32_t                       commandBufferCount;
    const VkCommandBuffer*         pCommandBuffers;
    uint32_t                       signalSemaphoreCount;
    const VkSemaphore*             pSignalSemaphores;
} VkSubmitInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `waitSemaphoreCount` is the number of semaphores upon which to wait before executing the command buffers for the batch.
- `pWaitSemaphores` is a pointer to an array of [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) handles upon which to wait before the command buffers for this batch begin execution. If semaphores to wait on are provided, they define a [semaphore wait operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-waiting).
- `pWaitDstStageMask` is a pointer to an array of pipeline stages at which each corresponding semaphore wait will occur.
- `commandBufferCount` is the number of command buffers to execute in the batch.
- `pCommandBuffers` is a pointer to an array of [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html) handles to execute in the batch.
- `signalSemaphoreCount` is the number of semaphores to be signaled once the commands specified in `pCommandBuffers` have completed execution.
- `pSignalSemaphores` is a pointer to an array of [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) handles which will be signaled when the command buffers for this batch have completed execution. If semaphores to be signaled are provided, they define a [semaphore signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-signaling).

## Description

The order that command buffers appear in `pCommandBuffers` is used to determine [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order), and thus all the [implicit ordering guarantees](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-implicit) that respect it. Other than these implicit ordering guarantees and any [explicit synchronization primitives](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization), these command buffers **may** overlap or otherwise execute out of order.

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) of each [semaphore wait operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-waiting) defined by this structure is limited to operations in stages indicated by the corresponding element of `pWaitDstStageMask`.

> A common scenario for using `pWaitDstStageMask` with values other than [VK\_PIPELINE\_STAGE\_ALL\_COMMANDS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) is when synchronizing a window system presentation operation against subsequent command buffers which render the next frame. In this case, a presentation image **must** not be overwritten until the presentation operation completes, but other pipeline stages **can** execute without waiting. A mask of [VK\_PIPELINE\_STAGE\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) prevents subsequent color attachment writes from executing until the semaphore signals. Some implementations **may** be able to execute transfer operations and/or pre-rasterization work before the semaphore is signaled.
>
> If an image layout transition needs to be performed on a presentable image before it is used in a framebuffer, that **can** be performed as the first operation submitted to the queue after acquiring the image, and **should** not prevent other work from overlapping with the presentation operation. For example, a `VkImageMemoryBarrier` could use:
>
> - `srcStageMask` = [VK\_PIPELINE\_STAGE\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
> - `srcAccessMask` = 0
> - `dstStageMask` = [VK\_PIPELINE\_STAGE\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
> - `dstAccessMask` = [VK\_ACCESS\_COLOR\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) | [VK\_ACCESS\_COLOR\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).
> - `oldLayout` = [VK\_IMAGE\_LAYOUT\_PRESENT\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
> - `newLayout` = [VK\_IMAGE\_LAYOUT\_COLOR\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
>
> Alternatively, `oldLayout` **can** be [VK\_IMAGE\_LAYOUT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), if the image’s contents need not be preserved.
>
> This barrier accomplishes a dependency chain between previous presentation operations and subsequent color attachment output operations, with the layout transition performed in between, and does not introduce a dependency between previous work and any [pre-rasterization shader stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization)s. More precisely, the semaphore signals after the presentation operation completes, the semaphore wait stalls the [VK\_PIPELINE\_STAGE\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) stage, and there is a dependency from that same stage to itself with the layout transition performed in between.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPipelineStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkQueueSubmit](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSubmit.html)
