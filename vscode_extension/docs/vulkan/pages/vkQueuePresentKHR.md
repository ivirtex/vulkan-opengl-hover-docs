[**vkQueuePresentKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) — Queue an image for presentation

After queueing all rendering commands and transitioning the image to the correct layout, to queue an image for presentation, call:

```c
// Provided by VK_KHR_swapchain
VkResult vkQueuePresentKHR(
    VkQueue queue,
    const VkPresentInfoKHR* pPresentInfo);
```

## Parameters

- `queue` is a queue that is capable of presentation to the target surface’s platform on the same device as the image’s swapchain.
- `pPresentInfo` is a pointer to a [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html) structure specifying parameters of the presentation.

## Description

> There is no requirement for an application to present images in the same order that they were acquired - applications can arbitrarily present any image that is currently acquired.

> The origin of the native orientation of the surface coordinate system is not specified in the Vulkan Specification; it depends on the platform. For most platforms the origin is by default upper-left, meaning the pixel of the presented [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) at coordinates (0,0) would appear at the upper left pixel of the platform surface (assuming [VK\_SURFACE\_TRANSFORM\_IDENTITY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html), and the display standing the right way up).

The result codes [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) and [VK\_SUBOPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) have the same meaning when returned by `vkQueuePresentKHR` as they do when returned by `vkAcquireNextImageKHR`. If any `swapchain` member of `pPresentInfo` was created with [VK\_FULL\_SCREEN\_EXCLUSIVE\_APPLICATION\_CONTROLLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html), [VK\_ERROR\_FULL\_SCREEN\_EXCLUSIVE\_MODE\_LOST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned if that swapchain does not have exclusive full-screen access, possibly for implementation-specific reasons outside of the application’s control. If multiple swapchains are presented, the result code is determined by applying the following rules in order:

- If the device is lost, [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.
- If any of the target surfaces are no longer available the error [VK\_ERROR\_SURFACE\_LOST\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.
- If any of the presents would have a result of [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) if issued separately then [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.
- If any of the presents would have a result of [VK\_ERROR\_PRESENT\_TIMING\_QUEUE\_FULL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) if issued separately then [VK\_ERROR\_PRESENT\_TIMING\_QUEUE\_FULL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.
- If any of the presents would have a result of [VK\_ERROR\_FULL\_SCREEN\_EXCLUSIVE\_MODE\_LOST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) if issued separately then [VK\_ERROR\_FULL\_SCREEN\_EXCLUSIVE\_MODE\_LOST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.
- If any of the presents would have a result of [VK\_SUBOPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) if issued separately then [VK\_SUBOPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.
- Otherwise [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.

Any writes to memory backing the images referenced by the `pImageIndices` and `pSwapchains` members of `pPresentInfo`, that are available before [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) is executed, are automatically made visible to the read access performed by the presentation engine. This automatic visibility operation for an image happens-after the semaphore wait operation, and happens-before the presentation engine accesses the image.

Presentation is a read-only operation that will not affect the content of the presentable images. Upon reacquiring the image and transitioning it away from the [VK\_IMAGE\_LAYOUT\_PRESENT\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) layout, the contents will be the same as they were prior to transitioning the image to the present source layout and presenting it. However, if a mechanism other than Vulkan is used to modify the platform window associated with the swapchain, the content of all presentable images in the swapchain becomes [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

Calls to `vkQueuePresentKHR` **may** block, but **must** return in finite time. The processing of the presentation happens in issue order with other queue operations, but semaphores **must** be used to ensure that prior rendering and other commands in the specified queue complete before the presentation begins. The presentation command itself does not delay processing of subsequent commands on the queue. However, presentation requests sent to a particular queue are always performed in order. Exact presentation timing is controlled by the semantics of the presentation engine and native platform in use.

If an image is presented to a swapchain created from a display surface, the mode of the associated display will be updated, if necessary, to match the mode specified when creating the display surface. The mode switch and presentation of the specified image will be performed as one atomic operation.

Queueing an image for presentation defines a set of *queue operations*, including waiting on the semaphores and submitting a presentation request to the presentation engine. However, the scope of this set of queue operations does not include the actual processing of the image by the presentation engine.

If `vkQueuePresentKHR` fails to enqueue the corresponding set of queue operations, it **may** return [VK\_ERROR\_OUT\_OF\_HOST\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) or [VK\_ERROR\_OUT\_OF\_DEVICE\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). If it does, the implementation **must** ensure that the state and contents of any resources or synchronization primitives referenced are unaffected by the call or its failure.

If `vkQueuePresentKHR` fails in such a way that the implementation is unable to make that guarantee, the implementation **must** return [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

However, if the presentation request is rejected by the presentation engine with an error [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), [VK\_ERROR\_FULL\_SCREEN\_EXCLUSIVE\_MODE\_LOST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), [VK\_ERROR\_PRESENT\_TIMING\_QUEUE\_FULL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), or [VK\_ERROR\_SURFACE\_LOST\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), the set of queue operations is still considered to be enqueued and thus any [semaphore wait operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-waiting) specified in [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html) will execute when the corresponding queue operation is complete.

`vkQueuePresentKHR` releases the [acquisition](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#swapchain-wsi-acquisition) of the images referenced by `pImageIndices`. Presenting a shared presentable image does not release the acquisition. The queue family corresponding to the queue `vkQueuePresentKHR` is executed on **must** have ownership of the presented images as defined in [Resource Sharing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-sharing). `vkQueuePresentKHR` does not alter the queue family ownership, but presented images whose acquisition has been released **must** not be used again before they have been reacquired using `vkAcquireNextImageKHR`.

> The application **can** continue to present any acquired images from a retired swapchain as long as the swapchain has not entered a state that causes [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) to return [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Valid Usage

- Each element of `pSwapchains` member of `pPresentInfo` **must** be a swapchain that is created for a surface for which presentation is supported from `queue` as determined using a call to `vkGetPhysicalDeviceSurfaceSupportKHR`
- If more than one member of `pSwapchains` was created from a display surface, all display surfaces referenced that refer to the same display **must** use the same display mode
- If more than one member of `pSwapchains` was created from a display surface, all display surfaces referenced that refer to the same display **must** use the same [`stereoType`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#wsi-displaySurfaceStereoType)
- When a semaphore wait operation referring to a binary semaphore defined by the elements of the `pWaitSemaphores` member of `pPresentInfo` executes on `queue`, there **must** be no other queues waiting on the same semaphore
- All elements of the `pWaitSemaphores` member of `pPresentInfo` **must** be created with a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_BINARY](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)
- All elements of the `pWaitSemaphores` member of `pPresentInfo` **must** reference a semaphore signal operation that has been submitted for execution and any [semaphore signal operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-signaling) on which it depends **must** have also been submitted for execution

### Host Synchronization

- Host access to `queue` **must** be externally synchronized if it was not created with [VK\_DEVICE\_QUEUE\_CREATE\_INTERNALLY\_SYNCHRONIZED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html)

### Command Properties

- **Command Buffer Levels** -
- **Render Pass Scope** -
- **Video Coding Scope** -
- **Supported Queue Types** Any
- **Command Type** -

### Return Codes

On success, this command returns

`VK_SUBOPTIMAL_KHR`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_FULL_SCREEN_EXCLUSIVE_MODE_LOST_EXT`, `VK_ERROR_OUT_OF_DATE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_PRESENT_TIMING_QUEUE_FULL_EXT`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_swapchain](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain.html), [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
