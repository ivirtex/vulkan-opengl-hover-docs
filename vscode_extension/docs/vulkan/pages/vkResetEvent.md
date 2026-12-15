[**vkResetEvent**](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetEvent.html) — Reset an event to non-signaled state

To set the state of an event to unsignaled from the host, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkResetEvent(
    VkDevice device,
    VkEvent event);
```

## Parameters

- `device` is the logical device that owns the event.
- `event` is the event to reset.

## Description

When [vkResetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetEvent.html) is executed on the host, it defines an *event unsignal operation* which resets the event to the unsignaled state.

If `event` is already in the unsignaled state when [vkResetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetEvent.html) is executed, then [vkResetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetEvent.html) has no effect, and no event unsignal operation occurs.

### Valid Usage

- There **must** be an execution dependency between `vkResetEvent` and the execution of any [vkCmdWaitEvents](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents.html) that includes `event` in its `pEvents` parameter
- There **must** be an execution dependency between `vkResetEvent` and the execution of any [vkCmdWaitEvents2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2.html) that includes `event` in its `pEvents` parameter
- `event` **must** not have been created with [VK\_EVENT\_CREATE\_DEVICE\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlagBits.html)

### Host Synchronization

- Host access to `event` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html)
