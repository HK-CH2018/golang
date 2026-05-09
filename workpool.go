```
package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

type Task func()
type Pool struct {
	worknum int            // 控制并发线程数量
	task    chan Task      // 控制同时提交的任务数
	wg      sync.WaitGroup // 用于负责等待所有任务都执行完
	execNum int
}

func newPool(num int, chNum int) *Pool {
	return &Pool{
		worknum: num,
		task:    make(chan Task, chNum),
		wg:      sync.WaitGroup{},
		execNum: 0,
	}
}

// 消费者执行：单条任务 panic 只影响本条，不拖垮进程与其它 worker
func (p *Pool) work() {
	for v := range p.task {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("task panic: %v\n%s\n", r, debug.Stack())
				}
			}()
			defer p.wg.Done()
			v()
		}()
		p.execNum++
		time.Sleep(1 * time.Second)
	}
}

// 启动10个线程执行任务
func (p *Pool) start() {
	for i := 0; i < p.worknum; i++ {
		go p.work()
	}
}

// 生产者向 channel 提交 worknum 个任务（每个元素是执行时才调用的 Task）
func (p *Pool) submit(worknum int) {
	for i := 0; i < worknum; i++ {
		p.wg.Add(1)
		workIndex := i
		p.task <- func() {
			fmt.Println("exec work", workIndex)
		}
	}
}

func (p *Pool) stop() {
	close(p.task)
}

func main() {
	start := time.Now()
	cpuNum := runtime.NumCPU() * 2
	fmt.Println("cpu num ", cpuNum)
	pool := newPool(10, 100)
	pool.start()
	pool.submit(136)
	pool.wg.Wait()
	pool.stop()
	fmt.Println("end ", pool.execNum)
	elapsed := time.Since(start)
	fmt.Printf("总耗时: %d ms\n", elapsed.Milliseconds())
}


```
我们重点澄清了三个概念    
worker 数量：控制真正的并发数，也就是同时有多少个任务在执行    
channel：作为任务队列，负责把任务从生产者传给 worker，并在队列满时阻塞      
WaitGroup：负责等待所有已提交任务真正执行完成      
关于 channel，你一开始以为它是控制并发粒度的。后来明确了：channel 容量不是并发数。无缓冲 channel 不代表只能执行一个任务，只要有 10 个 worker，就仍然最多同时执行 10 个任务。channel 的容量只决定可以额外排队多少任务。

比如：

make(chan Task)
表示没有额外排队空间，worker 都忙时提交任务会阻塞。

make(chan Task, 20)
表示最多可以额外排队 20 个任务，但真正同时执行的任务数仍然由 worker 数量决定。    
最后讨论了性能优化。结论是：

调大 worker 数量会提高处理速度
调大 channel 容量通常不会提高处理速度
因为 worker 是真正干活的人，channel 只是排队窗口。比如 100 个任务，每个 1 秒：


