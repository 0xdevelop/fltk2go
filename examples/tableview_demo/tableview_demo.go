package tableview_demo

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/tableview"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// Server 服务器数据结构
type Server struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	IP     string `json:"ip"`
	Status string `json:"status"`
}

// ServerList 服务器列表结构
type ServerList struct {
	Servers []Server `json:"servers"`
}

// ServerTableDataSource 实现了 tableview.DataSource 接口
type ServerTableDataSource struct {
	servers []Server
}

// ServerTableDelegate 实现了 tableview.Delegate 接口
type ServerTableDelegate struct{}

// NumberOfRows 返回表格行数
func (ds *ServerTableDataSource) NumberOfRows(tv *tableview.TableView) int {
	return len(ds.servers)
}

// CellForColumn 返回指定行的单元格
func (ds *ServerTableDataSource) CellForColumn(tv *tableview.TableView, row, col int) *tableview.TableViewCell {
	if row < 0 || row >= len(ds.servers) {
		return nil
	}

	cell := tv.Dequeue("server_cell")
	if cell == nil {
		cell = tableview.NewCell("server_cell")
	}
	server := ds.servers[row]
	cell.SetText([]string{server.ID, server.Name, server.IP, server.Status}[col])

	return cell
}

// DidSelectRow 处理行选择事件
func (delegate *ServerTableDelegate) DidSelectRow(tv *tableview.TableView, row int) {
	fmt.Printf("选中了第 %d 行\n", row)
}

// RowHeight 返回行高
func (delegate *ServerTableDelegate) RowHeight(tv *tableview.TableView, row int) int {
	return 0 // 使用默认行高
}

func BuildView(parent *view.UIView) view.Viewable {
	// 加载服务器数据
	servers, err := loadServers()
	if err != nil {
		fmt.Printf("加载服务器数据失败: %v\n", err)
		return nil
	}

	// 标题
	title := label.NewUILabelWithOptions(&foundation.Rect{X: 24, Y: 24, Width: 600, Height: 36}, "服务器列表", label.StyleFor(label.Title))
	parent.AddSubview(title)

	// 刷新按钮
	refreshBtn := button.NewUIButton(&foundation.Rect{X: 684, Y: 24, Width: 100, Height: 36}, "刷新数据").SetVariant(button.Primary)
	parent.AddSubview(refreshBtn)

	// 创建表格视图
	tv, err := tableview.New(24, 76, 760, 480)
	if err != nil {
		fmt.Printf("创建表格失败: %v\n", err)
		return nil
	}

	for _, column := range []tableview.TableColumn{
		{Identifier: "id", Title: "编号", Width: 100},
		{Identifier: "name", Title: "名称", Width: 240},
		{Identifier: "ip", Title: "IP 地址", Width: 240},
		{Identifier: "status", Title: "状态", Width: 160},
	} {
		tv.AddColumn(column)
	}

	// 添加表格到窗口
	parent.AddSubview(tv)

	// 设置数据源和代理
	dataSource := &ServerTableDataSource{servers: servers.Servers}
	delegate := &ServerTableDelegate{}
	tv.SetDataSource(dataSource)
	tv.SetDelegate(delegate)

	// 初始日志
	fmt.Println("表格视图演示程序启动成功")
	fmt.Printf("加载服务器数据完成，共 %d 台服务器\n", len(servers.Servers))

	// 刷新按钮事件处理
	refreshBtn.OnTouchUpInside(func() {
		fmt.Println("刷新服务器数据")
		// 模拟刷新数据
		newServers, err := loadServers()
		if err == nil {
			dataSource.servers = newServers.Servers
			tv.ReloadData()
			fmt.Printf("刷新完成，共 %d 台服务器\n", len(newServers.Servers))
		} else {
			fmt.Printf("刷新失败: %v\n", err)
		}
	})

	return nil
}

// loadServers 从 JSON 文件加载服务器数据，兼容 examples 根目录和示例目录两种运行方式。
func loadServers() (*ServerList, error) {
	var data []byte
	var err error
	for _, filename := range []string{"tableview_demo/servers.json", "servers.json"} {
		data, err = os.ReadFile(filename)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	// 解析JSON
	var serverList ServerList
	err = json.Unmarshal(data, &serverList)
	if err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return &serverList, nil
}
