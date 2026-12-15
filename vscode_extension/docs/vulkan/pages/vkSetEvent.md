[**vkSetEvent**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetEvent.html) — Set an event to signaled state

To set the state of an event to signaled from the host, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkSetEvent(
    VkDevice device,
    VkEvent event);
```

## Parameters

- `device` is the logical device that owns the event.
- `event` is the event to set.

## Description

When [vkSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetEvent.html) is executed on the host, it defines an *event signal operation* which sets the event to the signaled state.

If `event` is already in the signaled state when [vkSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetEvent.html) is executed, then [vkSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetEvent.html) has no effect, and no event signal operation occurs.

> If a command buffer is waiting for an event to be signaled from the host, the application must signal the event before submitting the command buffer, as described in the [queue forward progress](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-submission-progress) section.

### Valid Usage

- `event` **must** not have been created with [VK\_EVENT\_CREATE\_DEVICE\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlagBits.html)
- `event` **must** not be waited on by a command buffer in the [pending state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle)

### Host Synchronization

- Host access to `event` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html)
