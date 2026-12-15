[**vkQueueSubmit2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSubmit2.html) — Submits command buffers to a queue

To submit command buffers to a queue, call:

```c
// Provided by VK_VERSION_1_3
VkResult vkQueueSubmit2(
    VkQueue queue,
    uint32_t submitCount,
    const VkSubmitInfo2* pSubmits,
    VkFence fence);
```

```c
// Provided by VK_KHR_synchronization2
// Equivalent to vkQueueSubmit2
VkResult vkQueueSubmit2KHR(
    VkQueue queue,
    uint32_t submitCount,
    const VkSubmitInfo2* pSubmits,
    VkFence fence);
```

## Parameters

- `queue` is the queue that the command buffers will be submitted to.
- `submitCount` is the number of elements in the `pSubmits` array.
- `pSubmits` is a pointer to an array of [VkSubmitInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo2.html) structures, each specifying a command buffer submission batch. Command buffers and semaphores specified in this array **may** be accessed at any point until the [queue operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-submission) they define complete execution on the device.
- `fence` is an **optional** handle to a fence to be signaled once all submitted command buffers have completed execution. If `fence` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), it defines a [fence signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fences-signaling). If it is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), `fence` **may** be accessed at any point until this command completes on the device.

## Description

`vkQueueSubmit2` is a [queue submission command](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-submission), with each batch defined by an element of `pSubmits`.

The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) of each [semaphore signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-signaling) defined by this command includes every command in the same batch that the signal operation is defined in, and all commands that occur earlier in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order). The scope is limited by the `stageMask` member of the [VkSemaphoreSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSubmitInfo.html) used to define each such operation.

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) of each [semaphore wait operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-waiting) defined by this command includes every command in the same batch that the wait operation is defined in, and all commands that occur later in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order). The scope is limited by the `stageMask` member of the [VkSemaphoreSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSubmitInfo.html) used to define each such operation.

If any command buffer submitted to this queue is in the [executable state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle), it is moved to the [pending state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle). Once execution of all submissions of a command buffer complete, it moves from the [pending state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle), back to the [executable state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle). If a command buffer was recorded with the [VK\_COMMAND\_BUFFER\_USAGE\_ONE\_TIME\_SUBMIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferUsageFlagBits.html) flag, it instead moves back to the [invalid state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).

If `vkQueueSubmit2` fails, it **may** return [VK\_ERROR\_OUT\_OF\_HOST\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) or [VK\_ERROR\_OUT\_OF\_DEVICE\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). If it does, the implementation **must** ensure that the state and contents of any resources or synchronization primitives referenced by the submitted command buffers and any semaphores referenced by `pSubmits` is unaffected by the call or its failure. If `vkQueueSubmit2` fails in such a way that the implementation is unable to make that guarantee, the implementation **must** return [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). See [Lost Device](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-lost-device).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSubmit2.html#_description)

### Host Synchronization

- Host access to `queue` **must** be externally synchronized if it was not created with [VK\_DEVICE\_QUEUE\_CREATE\_INTERNALLY\_SYNCHRONIZED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html)
- Host access to `fence` **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** -
- **Render Pass Scope** -
- **Video Coding Scope** -
- **Supported Queue Types** Any
- **Command Type** -

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html), [VkSubmitInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo2.html)
