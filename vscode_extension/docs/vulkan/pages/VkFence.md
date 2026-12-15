[**VkFence**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html) — Opaque handle to a fence object

Fences are a synchronization primitive that **can** be used to insert a dependency from a queue to the host. Fences have two states - signaled and unsignaled. A fence **can** be signaled as part of the execution of a [queue submission](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-submission) command. Fences **can** be unsignaled on the host with [vkResetFences](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetFences.html). Fences **can** be waited on by the host with the [vkWaitForFences](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitForFences.html) command, and the current state **can** be queried with [vkGetFenceStatus](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFenceStatus.html).

The internal data of a fence **may** include a reference to any resources and pending work associated with signal or unsignal operations performed on that fence object, collectively referred to as the fence’s *payload*. Mechanisms to import and export that internal data to and from fences are provided [below](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfo.html). These mechanisms indirectly enable applications to share fence state between two or more fences and other synchronization primitives across process and API boundaries.

Fences are represented by `VkFence` handles:

```c
// Provided by VK_VERSION_1_0
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkFence)
```
